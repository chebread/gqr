package main

import (
	"fmt"
	"os"

	"github.com/fatih/color"
	"github.com/skip2/go-qrcode"
)

// TODO: -o 하면 저장될 디렉토리 설정할 수 있게 하기.
// TODO: -h / -V 추가하기.
// TODO: --save 할 때만 파일 저장하게 하기.

func main() {
	PrintfBoldRed := color.New(color.FgRed, color.Bold).PrintfFunc()
	// PrintfBoldCyan := color.New(color.FgCyan, color.Bold).PrintfFunc()
	// len(os.Args)은 1부터이며 os.Args[0]은 무의미 값임을 유의하라.
	if len(os.Args) > 1 {

		for i := 1; i < len(os.Args); i++ {
			data := os.Args[i]
			qr, err := qrcode.New(data, qrcode.Medium)
			if err != nil {
				fmt.Println("error: QR code generation")
				continue
			}

			// print
			qrString := qr.ToString(false)
			fmt.Print("\n" + qrString)
			PrintfBoldRed("%s\n", data)

			// save
			// filename := fmt.Sprintf("qr_%d.png", i)
			// outputDir := "."
			// savePath := filepath.Join(outputDir, filename)
			// err = qr.WriteFile(256, savePath)
			// if err != nil {
			// 	fmt.Println("error: File save")
			// 	continue
			// }

			// PrintfBoldCyan("Saved file: %s\n", filename)
		}
		fmt.Println()

	}

}
