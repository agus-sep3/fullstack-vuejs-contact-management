package logger

import (
	"log"
	"os"
)

var (
	infoLogger  *log.Logger
	warnLogger  *log.Logger
	errorLogger *log.Logger
	fatalLogger *log.Logger
)

func init() {
	infoLogger = log.New(os.Stdout, "INFO: ", log.Ldate|log.Ltime|log.Lshortfile)
	warnLogger = log.New(os.Stdout, "WARN: ", log.Ldate|log.Ltime|log.Lshortfile)
	errorLogger = log.New(os.Stderr, "ERROR: ", log.Ldate|log.Ltime|log.Lshortfile)
	fatalLogger = log.New(os.Stderr, "FATAL: ", log.Ldate|log.Ltime|log.Lshortfile)
}

// Info logs an info message
func Info(message string) {
	infoLogger.Println(message)
}

// Warn logs a warning message
func Warn(message string) {
	warnLogger.Println(message)
}

// Error logs an error message
func Error(message string, err error) {
	if err != nil {
		errorLogger.Printf("%s: %v", message, err)
	} else {
		errorLogger.Println(message)
	}
}

// Fatal logs a fatal message and exits
func Fatal(message string, err error) {
	if err != nil {
		fatalLogger.Fatalf("%s: %v", message, err)
	} else {
		fatalLogger.Fatalln(message)
	}
}