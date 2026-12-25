# control #

This is a simple tool for teaching the basics of classic control theory,
but can also be used for more general calculations and creating basic charts.
You can use it as an advanced pocket calculator, which lives in your browser.

Essentially, it came about because I was unhappy with having to force students 
to install tools like MATLAB or Scilab on their laptops. Furthermore, in my experience, 
Scilab isn't particularly stable (though that could also be my fault).

This is a web service designed primarily to enable students to create most of the 
diagrams required in a course on control theory. It is possible to
create Nyquist plots, Bode plots and root locus analysis plots (Evans plots).
It is also possible to calculate the response of linear and nonlinear systems for 
arbitrary input signals. 
It works on Android and iOS tablets, Windows, Linux and MacOS.
Although the app can run on a smartphone, it is not a suitable platform because 
the screen is too small.
Since you'll be editing short scripts, a physical keyboard is recommended.

There is a [static website](https://hneemann.github.io/control/) that can be used to test the app. However, 
on this static page, it is not possible to store scripts on the server. If this 
application is to be used in a class, it is easiest for students if the service 
is hosted on a server within the university network. Since all calculations take 
place in the browser, only a low-spec server is required. 
An OIDC login is implemented which makes authentication and authorization easier.

# Usage #

Go to this [page](https://hneemann.github.io/control/), click the help 
icon <img src="/server/assets/help.svg" width="15"> and choose one of the examples.

# Running Locally #

If you want to run the application on your local machine, you need to install 
[Go](https://go.dev/). 
Then you can clone the repository and run the following command.
```
go run . -onServer -folder=data
```
Replace `data` with the full path to a folder where you want to store your scripts.

After starting the server, you can open a browser and go to
```
http://localhost:8080
```
Now you can create a new user and your own scripts and store them on your local machine.

If you want to execute the calculations in the browser you have to omit the `-onServer` option. 
In this case, the scripts are not executed on the server, but in the browser instead.
To make this possible the app needs to be compiled to WEB-Assembly. 
To do this, you have to go to the folder `server/wasm` and run the command:
```
./build.sh
```
Although the calculations can be performed in the browser, this is not recommended if 
you run the server on your own machine. Running them on the server allows for 
multi-core processing, which significantly increases the speed of certain calculations. 
This is not yet possible 
in the browser because WebAssembly currently lacks multi-threading support.
Only if there are multiple users using the server at the same time, it is recommended 
to run the calculations in the browser, because this distributes the load.

# Implementation #

The engine is based on this [parser](https://github.com/hneemann/parser2).
There are some additional first-class types that can be used. One is the 
polynomial. Polynomials can be added, subtracted and multiplied. If two 
polynomials are divided, the result is a linear system as a further 
first-class type. Linear systems can also be added, subtracted, 
multiplied and divided. There is the constant `s` which corresponds to a 
polynomial `a*x+b`, where `b=0` and `a=1`. This way it is possible to
create a linear system by simply typing `(s+2)/((s+3)*(s+1))` which 
feels very natural.

The parser itself generates a single result value, which is output as HTML. 
The result can be a list or a set. Graphical images can also be a result 
value and are displayed as SVG. They are also additional first-class types 
that can be contained in lists, for example, if several graphics are to be 
output.

It is possible to compile the parser to WEB-Assembly and run it in the browser. 
In this case, the script, which serves as input for the parser, does not leave 
the browser. The APP can therefore be operated as a static WEB page.

# Limits #

The roots of the polynomials are determined using Newton's method, followed by a 
deflation of the polynomial. This is a simple method, but it's faster than 
Durand-Kerner or Aberth-Ehrlich if the order of the polynomial is small.

The simulation of linear systems is for now done by using the Euler method, with a 
fixed number of steps which is good enough for most simple cases, but may not 
be sufficient for simulating more complex systems.

# Examples #

## Bode Plot ##

The script for the Bode plot looks like this: 

<!-- if modified, also modify the test in polynomial/parser_test.go -->
```
let g  = 70/((s+1)*(s+2)*(s+2.5));
let kp = 0.11;
let Ti = 2.0;
let k  = pid(kp,Ti);

plot(
  g.bode(green, "G"),
  k.bode(blue, "K"),
  (k*g).bode(black, "G_{0}")
)
```
The result looks like this

![Bode plot](/bode.svg)

## Evans Plot ##

This script shows how to create an Evans plot. The `evans` method creates a list of 
multiple plot contents, containing the root locus itself, the zeros, the poles and 
also the polar grid and the asymptotes. 

<!-- if modified, also modify the test in polynomial/parser_test.go -->
```
let g = (s^2+2.5*s+2.225)/(s*(s+1)*(s+2)*(s+3)*(s+4));

plot(
  g.evans(150),
).xBounds(-4.5, 0.2)
 .yBounds(-2, 2)
 ```

![Evans plot](/evans.svg)

## Root Locus ##

This example shows, how to plot a root locus. In this case the parameter Tᵢ of a 
PID controller is varied. The `rootLocus` function is used to create the root 
locus in between the given bounds.

<!-- if modified, also modify the test in polynomial/parser_test.go -->
```
let G = 70/((s+1)*(s+2)*(s+2.5));

plot(
  text(-2.2, 1.9, "Root Locus Plot varying T_{I}"),
  (Ti->(pid(0.1,Ti)*G).loop()).rootLocus(0.1, 10, "T_{I}")
).legendPos(-2.7,-1.4)
```

![Root Locus](/rootLocus.svg)

## Solid of Revolution ##

Also 3d plots are possible. This example shows, how to plot a solid of revolution.

<!-- if modified, also modify the test in polynomial/parser_test.go -->
```
func sor(r, phi)
  vec(r*cos(phi), r*sin(phi), r^2);

plot3d(
  sor.solid3d()
     .uBounds(0, 3)
     .vBounds(0, 2*pi)
     .color(black.fill(red.darker(50)), red)
).xBounds(-4.5, 4.5)
 .yBounds(-4.5, 4.5)
 .zBounds( 0  , 9  )
```

![Solid of Revolution](/rot.svg)
