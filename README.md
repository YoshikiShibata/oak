# oak
Oak is a command line tool for Java. Oak is inspired by "go" tool for the Go programming language.

Oak is not a general purpose tool to compile and run any Java projects, but a utility tool for me to compile solutions of Java exercises for in-house Java training courses.

Currently following commands are supported:

* oak help 
* oak run [-t seconds | -k seconds] [Java source file] [arguments]
* oak run [jar file]
* oak test [-v]
* oak doc [-src] [package.]class[.member]
* oak version

##  **How To Install:**

To install oak, you need [**go** command](https://golang.org/), which must be Go 1.18+.

1. You have to install oak with the following command:
```
go install github.com/YoshikiShibata/oak/v2@latest
```

2. **oak** command will be build as `$GOPATH/bin/oak`.

3. JUnit libraries are embedded in the **oak** command, so you don't need to set `OAK_HOME` environment variable any more. On the first run of `oak test`, they are written into the `junit` directory under the temporary directory (`/tmp/oak` by default).

4. For JavaFX application, you need to install JavaFX SDK from [OpenJFX](https://openjfx.io/). After installing JavaFX SDK, set `PATH_TO_FX` environment variable to its `lib` directory. Now oak automatically use `javafx.controls`, `javafx.fxml`, `javafx.web`, `javafx.swing`, and `javafx.graphics` modules if the environment variable is set, and also enables native access for JavaFX modules.
The version of JavaFX SDK should match the version of JDK: for example, use JavaFX 27 with JDK 27. Note that an old JavaFX SDK such as JavaFX 19 doesn't work with JDK 26 or later, because its `javafx.web` requires `jdk.jsobject` module which is no longer included in JDK.

5. For `oak doc`, extract `lib/src.zip` of your JDK into a directory and set `PATH_TO_JAVA_SRC` environment variable to that directory.

## **Commands**

To use oak, you have to change the currently directory to the directory where Java source files are located and then run oak command.

* **help** command shows the help messages.

* **run** command compiles the specified Java file and run its main method. If java file is not specified such as `oak run`, then all `.java` files are searched locally and the first one which has a line starting with either `public static void main` or `static public void main` will be considered as the java file. If no such java file is not found, then jar files are searched locally and the first one will be executed with `-jar`.
`-t` option specifies a timeout in seconds: if the program doesn't terminate within the timeout, it will be aborted as an error. `-k` option also specifies a timeout in seconds, but the program will be killed and treated as normal termination. `-k` is useful for checking that a program which never terminates, such as a JavaFX application, can be launched. For example, `oak run -k 5` runs the program for five seconds.

* **test** command compiles all JUnit-based (JUnit 4 and JUnit 5) test Java files and run all test methods.
`-v` option shows both names of test class and test method. `-run=` option accept a regular expression for filtering test methods. For example, `-run=.` will run all tests.
If tests will not be completed within one minute, then they will be aborted.

* **doc** command shows the Javadoc of a class, a method, a field or an enum constant, which is read from the Java source files under the directory specified by `PATH_TO_JAVA_SRC` environment variable. For example, `oak doc Integer.hashCode` shows the Javadoc of `hashCode` method of `Integer` class, `oak doc Integer.MAX_VALUE` shows the Javadoc of `MAX_VALUE` constant, and `oak doc Integer` shows the Javadoc of `Integer` class itself. A package name can be also specified such as `oak doc java.util.List.size`. If the class exists in more than one package, or more than one member has the name (such as overloaded methods), you are asked to select one of them by its number. `-src` option shows the source code instead of the Javadoc: for example, `oak doc -src Integer.hashCode` shows the lines of `hashCode` method from its annotations to its closing brace as they are, and `oak doc -src Integer` shows the whole source file. With `-src`, members without Javadoc such as private methods are also found, but members of nested classes are not. Unlike other commands, `doc` command can be run in any directory.

* **version** command shows the version of the oak command.

## **Notes**

* If source files and test files are located separately, then they must be located under `src` and `test` directories respectively.  
* The encoding of Java source files must be UTF-8.


Copyright (C) 2016, 2017, 2020 - 2022, 2026 Yoshiki Shibata. All rights reserved.
