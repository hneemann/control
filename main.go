package main

import (
	"context"
	"flag"
	"fmt"
	"github.com/hneemann/control/polynomial"
	"github.com/hneemann/control/server"
	"github.com/hneemann/control/server/data"
	"github.com/hneemann/control/server/gzipc"
	"github.com/hneemann/control/server/qr"
	"github.com/hneemann/session"
	"github.com/hneemann/session/fileSys"
	"github.com/hneemann/session/myOidc"
	"golang.org/x/text/language"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"
)

func retry(count int, delay time.Duration, task func() bool) bool {
	for i := range count {
		if i > 0 {
			log.Printf("Retry %d/%d in %v", i, count, delay)
			time.Sleep(delay)
		}
		if task() {
			return true
		}
	}
	return false
}

type persist struct{}

func (p persist) Init(_ fileSys.FileSystem, _ *data.UserData) error {
	return nil
}

func (p persist) Load(f fileSys.FileSystem) (*data.UserData, error) {
	r, err := f.Reader("data.json")
	if err != nil {
		return nil, fmt.Errorf("failed to create a reader for data.json: %w", err)
	}
	defer fileSys.CloseLog(r)
	return data.Load(r)
}

func (p persist) Save(f fileSys.FileSystem, data *data.UserData) error {
	w, err := f.Writer("data.json")
	if err != nil {
		return fmt.Errorf("failed to create a writer for data.json: %w", err)
	}
	defer fileSys.CloseLog(w)
	return data.Save(w)
}

func main() {
	dataFolder := flag.String("folder", "", "data folder")
	cert := flag.String("cert", "", "certificate")
	key := flag.String("key", "", "certificate")
	port := flag.Int("port", 8080, "port")
	lifeTime := flag.Int("lifeTime", 0, "deletes user data older than the given number of days. 0 means no deletion")
	debug := flag.Bool("debug", false, "debug mode. In this mode, the server does not enable browser caching. Also, user 'admin' with password 'admin' is created with a fixed session token. This does not work if OIDC is used!")
	onServer := flag.Bool("onServer", false, "execution on server, otherwise in browser")
	oidc := flag.Bool("oidc", false, "oidc mode")
	impressum := flag.String("impressum", "/assets/impressum.html", "impressums url")
	maxQrCodes := flag.Int("maxQrCodes", 100, "maximum number of QR codes")
	qrCodesLifeTime := flag.Int("qrLifeTime", 60, "QR code lifetime in minutes")
	qrHost := flag.String("qrHost", "", "QR code host. If not set, the host of the request is used. This is only relevant if the server is behind a reverse proxy.")
	flag.Parse()

	i18nFunc, err := server.LoadJSONTranslations(server.TemplateFS, "templates/i18n", language.English)
	if err != nil {
		panic(err)
	}

	log.Println("Folder:", *dataFolder)

	if *onServer {
		log.Println("Execution on server")
	} else {
		log.Println("Execution in browser")
	}

	var dm session.Manager[data.UserData]
	dm = session.NewFileManager[data.UserData](
		session.NewHashUser(
			session.NewFileSystemFactory(*dataFolder),
		),
		persist{})

	if *oidc {
		dm = myOidc.NewOidcDataManager[data.UserData](dm)
	}
	sc := session.NewSessionCache[data.UserData](dm, 4*time.Hour, time.Hour).
		SetUserLifeTime(*lifeTime)
	if *debug && !*oidc {
		err := sc.CreateDebugSession("admin", "admin", "debugTokenForAdmin")
		if err != nil {
			log.Fatal(err)
		}
	}

	defer sc.Close()

	mux := http.NewServeMux()

	if *oidc {
		isOidc := retry(3, time.Second*3, func() bool {
			sessionCreator := myOidc.CreateOidcSession(sc)
			return myOidc.RegisterLogin(mux, "/login", "/auth/callback", func(idToken map[string]any, w http.ResponseWriter) (string, error) {
				id, err := sessionCreator(idToken, w)
				if err == nil {
					log.Println("login from oidc with course", idToken["course"])
				}
				return id, err
			})
		})
		if !isOidc {
			log.Fatal("oidc not available!")
		}
	} else {
		login := server.Templates.Lookup("login.html")
		mux.HandleFunc("/login", sc.LoginHandlerFactory(login, func(request *http.Request) any {
			return i18nFunc(request)
		}))
		register := server.Templates.Lookup("register.html")
		mux.HandleFunc("/register", sc.RegisterHandlerFactory(register, func(request *http.Request) any {
			return i18nFunc(request)
		}))
	}

	if *debug {
		polynomial.Parser.GetParser().Debug(true)
	}

	qrGenerator := qr.New(*maxQrCodes, time.Duration(*qrCodesLifeTime)*time.Minute, *qrHost)

	examples := server.ReadExamples()
	mux.HandleFunc("/", sc.CheckSessionFunc(server.CreateMain(examples, *onServer, i18nFunc, *impressum, qrGenerator, !*oidc)))
	mux.HandleFunc("/documentation.html", server.CreateDocumentation())
	mux.Handle("/assets/", gzipc.New(Cache(http.FileServer(http.FS(server.Assets)), 180, !*debug), *debug))
	if *onServer {
		mux.HandleFunc("/execute/", sc.CheckSessionRestFunc(server.Execute))
	}
	mux.HandleFunc("/example/", sc.CheckSessionRestFunc(server.CreateExamples(examples)))
	mux.HandleFunc("/files/", sc.CheckSessionRestFunc(server.CreateFiles(*debug)))
	mux.HandleFunc("/qr/", sc.CheckSessionRestFunc(qrGenerator.CreateHandler(server.QrTemplate)))
	if !*oidc {
		mux.HandleFunc("/logout/", sc.LogoutHandler())
	}

	serv := &http.Server{Addr: ":" + strconv.Itoa(*port), Handler: mux}

	c := make(chan os.Signal, 1)
	signal.Notify(c, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		sig := <-c
		log.Print("terminated by signal ", sig.String())

		err := serv.Shutdown(context.Background())
		if err != nil {
			log.Println(err)
		}
		for {
			<-c
		}
	}()

	if *cert != "" && *key != "" {
		log.Printf("Starting server with TLS at port %d and cert %s", *port, *cert)
		err = serv.ListenAndServeTLS(*cert, *key)
	} else {
		log.Println("Starting server without TLS at port", *port)
		err = serv.ListenAndServe()
	}
	if err != nil {
		log.Println(err)
	}

}

func Cache(parent http.Handler, minutes int, enableCache bool) http.Handler {
	if enableCache {
		return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			writer.Header().Add("Cache-Control", "public, max-age="+strconv.Itoa(minutes*60))
			parent.ServeHTTP(writer, request)
		})
	} else {
		log.Println("browser caching disabled")
		return parent
	}
}
