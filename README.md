# VS Theme Studio

A Windows desktop editor for Visual Studio 2022 and 2026 color themes. The Go backend handles theme files, token repair and VSIX packaging. Wails serves the embedded HTML, CSS and JavaScript interface.

- Open .vsix, .zip and .pkgdef files and switch between theme variants.
- Inspect and edit tokens in the live editor, Solution Explorer, Output, Options, Extension Manager and Debug status previews.
- Edit BG and FG independently with Hex, RGB, HSV and alpha controls. Reset individual tokens to their original colors.
- Save all variants as .pkgdef, update an existing VSIX or package the active variant into a new VSIX with a fresh identity.

## Build on Windows

Install Go 1.25 or newer and the Microsoft Edge WebView2 Runtime. Put Go and the Wails CLI on PATH.

```powershell
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.0
go test ./...
wails build
```

Open `build/bin/vs-theme-studio.exe` to run the production build. Use `wails dev` for development. The frontend is embedded and requires no npm installation.


## GitHub releases

Push a version tag to build and publish a Windows x64 release automatically.

```powershell
git tag v0.1.0
git push origin v0.1.0
```

The Release workflow runs the Go tests, builds the executable using the Wails version from `go.mod`, and publishes a ZIP archive with SHA-256 checksums. The ZIP includes the executable and README. The release version is applied to the Windows executable metadata and About dialog during the build.

Release tags use `vMAJOR.MINOR.PATCH`. Running the application requires the Microsoft Edge WebView2 Runtime.
