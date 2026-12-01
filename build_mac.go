//go:build ignore

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func readVersion() string {
	raw, err := os.ReadFile("VERSION")
	if err != nil {
		fatalf("failed to read VERSION file: %v", err)
	}
	v := strings.TrimSpace(string(raw))
	if v == "" {
		fatalf("VERSION file is empty")
	}
	return v
}

func main() {
	appName := "Pyestro Studio"
	bundleID := "com.carlosxfelipe.pyestro-studio"
	version := readVersion()

	appBundle := appName + ".app"
	contentsDir := filepath.Join(appBundle, "Contents")
	macOSDir := filepath.Join(contentsDir, "MacOS")
	resourcesDir := filepath.Join(contentsDir, "Resources")

	fmt.Printf("🍎 Building macOS Application Bundle: %s\n", appBundle)

	_ = os.RemoveAll(appBundle)
	if err := os.MkdirAll(macOSDir, 0755); err != nil {
		fatalf("failed to create MacOS directory: %v", err)
	}
	if err := os.MkdirAll(resourcesDir, 0755); err != nil {
		fatalf("failed to create Resources directory: %v", err)
	}

	fmt.Println("🔨 Compiling Go binary (CGO_ENABLED=0)...")
	binPath := filepath.Join(macOSDir, appName)
	buildCmd := exec.Command("go", "build", "-trimpath", "-ldflags=-s -w", "-o", binPath, ".")
	buildCmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := buildCmd.CombinedOutput(); err != nil {
		fatalf("go build failed: %s (%v)", string(out), err)
	}

	icnsSrc := filepath.Join("assets", "app.icns")
	icnsDst := filepath.Join(resourcesDir, "app.icns")
	if data, err := os.ReadFile(icnsSrc); err == nil {
		fmt.Println("🎨 Copying app icon...")
		if err := os.WriteFile(icnsDst, data, 0644); err != nil {
			fatalf("failed to write app.icns: %v", err)
		}
	}

	fmt.Println("📝 Writing Info.plist and PkgInfo...")
	plistPath := filepath.Join(contentsDir, "Info.plist")
	plistContent := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>CFBundlePackageType</key>
    <string>APPL</string>
    <key>CFBundleInfoDictionaryVersion</key>
    <string>6.0</string>
    <key>CFBundleName</key>
    <string>%s</string>
    <key>CFBundleDisplayName</key>
    <string>%s</string>
    <key>CFBundleIdentifier</key>
    <string>%s</string>
    <key>CFBundleVersion</key>
    <string>%s</string>
    <key>CFBundleShortVersionString</key>
    <string>%s</string>
    <key>CFBundleExecutable</key>
    <string>%s</string>
    <key>CFBundleIconFile</key>
    <string>app.icns</string>
    <key>LSMinimumSystemVersion</key>
    <string>11.0</string>
    <key>NSHighResolutionCapable</key>
    <true/>
</dict>
</plist>
`, appName, appName, bundleID, version, version, appName)

	if err := os.WriteFile(plistPath, []byte(plistContent), 0644); err != nil {
		fatalf("failed to write Info.plist: %v", err)
	}

	_ = os.WriteFile(filepath.Join(contentsDir, "PkgInfo"), []byte("APPL????"), 0644)

	if _, err := exec.LookPath("codesign"); err == nil {
		fmt.Println("🔏 Applying ad-hoc codesign...")
		signCmd := exec.Command("codesign", "--force", "--deep", "--sign", "-", appBundle)
		if out, err := signCmd.CombinedOutput(); err != nil {
			fatalf("codesign failed: %s (%v)", string(out), err)
		}
	}

	dmgName := fmt.Sprintf("%s-%s-darwin-%s.dmg", strings.ReplaceAll(appName, " ", "-"), version, runtime.GOARCH)
	_ = os.Remove(dmgName)

	stagingDir, err := os.MkdirTemp("", "pyestro-studio-dmg-*")
	if err != nil {
		fatalf("failed to create dmg staging directory: %v", err)
	}
	defer os.RemoveAll(stagingDir)

	stagedApp := filepath.Join(stagingDir, appBundle)
	copyCmd := exec.Command("ditto", appBundle, stagedApp)
	if out, err := copyCmd.CombinedOutput(); err != nil {
		fatalf("failed to stage app bundle: %s (%v)", string(out), err)
	}
	if err := os.Symlink("/Applications", filepath.Join(stagingDir, "Applications")); err != nil {
		fatalf("failed to create Applications symlink: %v", err)
	}

	fmt.Printf("💿 Creating release disk image: %s\n", dmgName)
	dmgCmd := exec.Command("hdiutil", "create", "-volname", appName, "-srcfolder", stagingDir, "-ov", "-format", "UDZO", dmgName)
	if out, err := dmgCmd.CombinedOutput(); err != nil {
		fatalf("hdiutil create failed: %s (%v)", string(out), err)
	}

	fmt.Printf("✅ Successfully generated: %s\n", appBundle)
	fmt.Printf("✅ Successfully packaged: %s\n", dmgName)
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "❌ Error: "+format+"\n", args...)
	os.Exit(1)
}
