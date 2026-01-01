package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/skip2/go-qrcode"
)

// TODO: Edit help message

var ProgramVersion string = "development" // It will be replaced with a git tag.
var ProgramName string = "gqr"

func main() {
	// Define flag
	flagSet := flag.NewFlagSet(ProgramName, flag.ContinueOnError)

	var (
		showVersion    bool
		enableSave     bool
		outputDir      = "." // 기본 저장 경로는 현재 디렉토리
		positionalArgs []string
		flagArgs       []string
	)

	flagSet.BoolVar(&showVersion, "V", false, "Print version information")
	flagSet.BoolVar(&showVersion, "version", false, "Print version information")
	flagSet.BoolVar(&enableSave, "save", false, "Save the generated QR code")
	flagSet.BoolVar(&enableSave, "s", false, "Save the generated QR code")

	flagSet.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage of %s:\n", os.Args[0])
		flagSet.PrintDefaults()
		// fmt.Fprintf(os.Stderr, "foo\n")
	}

	// os.Args은 []string로서, 유효한 인덱스는 1부터이며 os.Args[0]은 무의미 값임을 유의하라.
	if len(os.Args) > 1 {
		// Parse flag
		args := os.Args[1:]
		for i := 0; i < len(args); i++ {
			arg := args[i]

			if strings.HasPrefix(arg, "--save") || strings.HasPrefix(arg, "-s") {
				enableSave = true

				var value string

				if strings.Contains(arg, "=") {
					parts := strings.SplitN(arg, "=", 2)
					if len(parts) == 2 {
						value = parts[1]
					}
				} else if i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
					value = args[i+1]
					i++
				}

				if value != "" {
					outputDir = value
				}

			} else if strings.HasPrefix(arg, "-") {
				flagArgs = append(flagArgs, arg)
			} else {
				positionalArgs = append(positionalArgs, arg)
			}
		}
		if err := flagSet.Parse(flagArgs); err != nil {
			// flagArgs에 담긴 플래그들이 사전에 정의된 플래그가 맞는지 확인.
			// 만약 없다면, 프로그램을 종료함.
			os.Exit(1) // 오류로 인해 종료됨(1)
		}

		// main logic
		if showVersion {
			fmt.Printf("%s %s\n", os.Args[0], ProgramVersion)
			os.Exit(0) // 정상 종료(0)
		}

		for i := 0; i < len(positionalArgs); i++ {
			data := positionalArgs[i]
			qr, err := qrcode.New(data, qrcode.Medium)
			if err != nil {
				PrintfBoldRed("error: QR code generation")
				continue
			}

			// print
			qrString := qr.ToString(false)
			fmt.Print("\n" + qrString)
			PrintfBoldWhite("%s\n", data)

			// save
			if enableSave {
				info, err := os.Stat(outputDir)
				if os.IsNotExist(err) {
					PrintfBoldRed("Error: The directory to be saved to '%s' does not exist\n", outputDir)
					continue
				} else if err != nil {
					PrintfBoldRed("Error: Problem checking directory '%s'\n", outputDir)
					continue
				}
				if !info.IsDir() {
					PrintfBoldRed("Error: The specified path '%s' is not a directory\n", outputDir)
					continue
				}

				// TODO: 이부분은 png/svg 이 두가지로 저장하게 하기.
				filename := fmt.Sprintf("qr_%d.png", i+1) // OS는 파일 이름에 사용할 수 없는 특수 문자들을 정해두고 있기에, data를 파일 이름을 할 수 없음.
				savePath := filepath.Join(outputDir, filename)
				if err := qr.WriteFile(256, savePath); err != nil {
					PrintfBoldRed("Error: Failed to save file '%s'\n", savePath)
					continue
				}
				PrintfBoldCyan("Saved file: %s\n", savePath)

			}
		}
		fmt.Println()
	} else {
		flagSet.Usage()
	}

}
