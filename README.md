# gqr
[[한국어](README.kr.md)]

`gqr` is a program that can generate and save QR codes in the terminal.

## Table of Contents
- [Features](#features)
- [How to use](#how-to-use)
- [Currently supported currencies](#currently-supported-currencies)
- [Installation](#installation)
- [Updating](#updating)
- [License](#license)

## Features
- Generate QR codes from any text input.
- Display QR codes directly in the terminal.
- Save QR codes as PNG image files.
- Specify a custom output directory for saved images.

## How to use
The basic syntax for gqr is as follows:
```shell
gqr [OPTIONS] <data>...
```

### Generate and Display in Terminal
```shell
gqr <data>...
```
To generate a QR code and display it in your terminal, simply provide the text as an argument.

```shell
# Generate a QR code for a simple string
> gqr "Hello, World!"
██████████████████████████████████████████████████████████
██████████████████████████████████████████████████████████
██████████████████████████████████████████████████████████
██████████████████████████████████████████████████████████
████████              ██    ██    ██              ████████
████████  ██████████  ██  ████  ████  ██████████  ████████
████████  ██      ██  ████  ██  ████  ██      ██  ████████
████████  ██      ██  ██        ████  ██      ██  ████████
████████  ██      ██  ██████  ██████  ██      ██  ████████
████████  ██████████  ████    ██████  ██████████  ████████
████████              ██  ██  ██  ██              ████████
████████████████████████    ██████████████████████████████
████████  ██    ██      ██    ██████  ████  ██    ████████
████████  ██      ████  ████  ██    ██████    ██  ████████
████████          ██    ██    ██    ██  ██████    ████████
████████    ██      ██    ██████  ██████    ██  ██████████
████████████████      ██    ██  ████    ████████  ████████
████████████████████████  ████  ██  ████  ██  ██  ████████
████████              ██  ██  ██████  ██  ████████████████
████████  ██████████  ██    ████    ██  ██    ████████████
████████  ██      ██  ████  ██████  ██          ██████████
████████  ██      ██  ██      ██    ██████      ██████████
████████  ██      ██  ██    ██    ██    ████  ████████████
████████  ██████████  ████  ██  ██        ██████  ████████
████████              ██  ██            ████  ████████████
██████████████████████████████████████████████████████████
██████████████████████████████████████████████████████████
██████████████████████████████████████████████████████████
██████████████████████████████████████████████████████████
Hello, World!
```

### Save QR Code as a PNG File
```shell
gqr <data>... --save / -s <target_directory>
```

Use the `--save` or `-s` flag to save the QR code as a PNG image.

By default, the image will be saved in the current directory.

```shell
# Save a QR code for a URL in the current directory
> gqr "https://github.com" --save / -s
...
Saved file: qr_https_github.com.png
```

You can also specify a target directory. The directory must exist. Both space-separated and equals-separated formats are supported.

```shell
# Save the QR code to a specific directory
> gqr "https://github.com" --save / -s path/to/images
...
Saved file: path/to/images/qr_My_Data.png
```

### Getting Help and Version Information
Use the `--help` or `-h` flag to see the help menu.

```shell
gqr --help / -h
```

Use the `--version` or `-V` flag to check the installed version of `gqr`.

```shell
gqr --version / -V
```

## Installation
### On macOS (Homebrew)
You can install `gqr` via Homebrew.

```shell
# First, tap your repository
brew tap your-username/homebrew-tap

# Then, install gqr
brew install gqr
```

### For other OS
1. Visit [the GitHub Releases page](https://github.com/chebread/gqr/releases) for `gqr`.
2. Download the appropriate file for your operating system and architecture.
3. Unachive the downloaded file.
4. Execute the `gqr` executable file.
5. For easier access, consider adding `gqr` executable file to your system's PATH environment variable.


## Updating
### On macOS (Homebrew)
If you installed `gqr` using Homebrew, you can easily upgrade to the latest version when it's released.

```shell
brew upgrade gqr
```

### For Other OS
For other OS, you will need to download the new version from [the GitHub Releases page](https://github.com/chebread/gqr/releases) for `gqr`.

Download the latest release for your system and replace your old executable file with the new one.


## LICENSE
MIT LICENSE &copy; 2025 Cha Haneum