package main

import "github.com/fatih/color"

var PrintfBoldRed = color.New(color.FgRed, color.Bold).PrintfFunc()
var PrintfBoldWhite = color.New(color.FgHiWhite, color.Bold).PrintfFunc()
var PrintfBoldCyan = color.New(color.FgCyan, color.Bold).PrintfFunc()
