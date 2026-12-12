package cmd

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/spf13/cobra"
)

var build = &cobra.Command{
	Use:   "build",
	Short: "build function of the ap tool, builds the Activity generating a signed .apk executable",
	Long:  `Builds Android APK executable directly from raw sources using SDK command-line tools.`,
	Run: func(cmd *cobra.Command, args []string) {
		switch os := runtime.GOOS; os {
		case "darwin":
			fmt.Println("macOS.")
		case "linux":
			fmt.Println("Linux.")
		case "windwos":
			fmt.Println("Widows.")
		default:
			fmt.Printf(" you have %s apknator cannot run on your machine.\n", os)
		}
		wrapper_build()

		//srcDir := filepath.Join(called_from, "src")
		//genDir := filepath.Join(called_from, "build", "gen")
		//javaFiles, err := findFiles(".java", srcDir, genDir)
		//if err != nil {
		//	panic(err)
		//}
		//if len(javaFiles) == 0 {
		//	panic(err)
		//}

	},
}

func init() {
	rootCmd.AddCommand(build)

}

func runCmd(name string, args ...string) error {
	fmt.Printf("\nExecuting: %s %s\n", name, strings.Join(args, " "))
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s failed: %w", name, err)
	}
	return nil
}

func wrapper_build() error {
	// 	runCmd(`~/android-sdk/bin/aapt2 compile --dir res -o build/compiled_res.zip`)
	//
	// runCmd(`~/android-sdk/bin/aapt2 link -I ~/android-sdk/platforms/android-36/android.jar --manifest AndroidManifest.xml -R build/compiled_res.zip --auto-add-overlay -o build/unsigned_base.apk --java build/gen/`)
	//
	// runCmd(`javac -source 8 -target 8 -classpath ~/android-sdk/platforms/android-36/android.jar -d 	/obj/ $(find src build/gen -type f -name "*.java")`)
	//
	// runCmd(`java -cp ~/android-sdk/bin/r8.jar com.android.tools.r8.D8 --lib ~/android-sdk/platforms/android-36/android.jar --output build/apk $(find build/obj -type f -name "*.class")`)
	//
	// runCmd(`zip -j build/unsigned_base.apk build/apk/classes.dex`)
	//
	// runCmd(`java -jar ~/android-sdk/bin/uber-apk-signer.jar --apks build/unsigned_base.apk --out dist/`)
	//
	// fmt.Println("\n Signed APK available	 in dist/")

	//clean up env
	os.RemoveAll(filepath.Join(called_from, "build"))
	os.RemoveAll(filepath.Join(called_from, "dist"))
	os.MkdirAll(filepath.Join(called_from, "build", "gen"), 0o755)
	os.Mkdir(filepath.Join(called_from, "build", "obj"), 0o755)
	os.Mkdir(filepath.Join(called_from, "build", "apk"), 0o755)
	os.Mkdir(filepath.Join(called_from, "dist"), 0o755)

	//path resolutition, put destinations here
	linkResolution()

	javac, err := exec.LookPath("javac")
	if err != nil {
		return fmt.Errorf("javac not found in PATH: %w", err)
	}
	fmt.Println(javac)

	java, err := exec.LookPath("java")
	if err != nil {
		return fmt.Errorf("java not found in PATH: %w", err)
	}
	fmt.Println(java)

	srcDir := filepath.Join(called_from, "src")
	genDir := filepath.Join(called_from, "build", "gen")
	objDir := filepath.Join(called_from, "build", "obj")
	apkDir := filepath.Join(called_from, "build", "apk")

	skipDirs := map[string]bool{
		"dist": true,
		".git": true,
	}

	aapt2 := filepath.Join(home, lt.Aapt2[1])
	android := filepath.Join(home, strings.ReplaceAll("android-%v", "%v", ver), lt.Android[1])
	r8 := filepath.Join(home, lt.R8[1])
	uber_signer := filepath.Join(home, lt.UberSigner[1])

	// aapt2 build
	if err := runCmd(aapt2, "compile", "--dir", "res", "-o", filepath.Join("build", "compiled_res.zip")); err != nil {
		panic(err)
	}

	// aapt2 linker
	if err := runCmd(
		aapt2, "link",
		"-I", android,
		"--manifest", "AndroidManifest.xml",
		"-R", filepath.Join("build", "compiled_res.zip"),
		"--auto-add-overlay",
		"-o", filepath.Join("build", "unsigned_base.apk"),
		"--java", genDir,
	); err != nil {
		return fmt.Errorf("scanning java files: %w", err)
	}
	javaFiles, err := findFiles(".java", skipDirs, called_from)
	if err != nil {
		return fmt.Errorf("scanning java files: %w", err)
	}
	if len(javaFiles) == 0 {
		return fmt.Errorf("no .java files found in %s or %s", srcDir, genDir)
	}
	fmt.Println("java files found:", javaFiles)
	// making R.java
	args := []string{
		"-source", "8",
		"-target", "8",
		"-classpath", android,
		"-d", objDir,
	}
	args = append(args, javaFiles...)
	if err := runCmd(javac, args...); err != nil {
		return fmt.Errorf("scanning java files: %w", err)
	}

	// links the classes all together
	classFiles, err := findFiles(".class", skipDirs, objDir)
	if err != nil {
		return fmt.Errorf("scanning java files: %w", err)
	}
	if len(classFiles) == 0 {
		return fmt.Errorf("no .class files found in %ss", objDir)
	}

	args = []string{
		"-cp", r8,
		"com.android.tools.r8.D8", "--lib",
		android,
		"--output", apkDir,
	}
	args = append(args, classFiles...)
	if err := runCmd(java, args...); err != nil {
		return fmt.Errorf("scanning java files: %w", err)
	}
	//adding the dex in the golrified zip file
	if err := injectDexIntoAPK(filepath.Join("build", "unsigned_base.apk"), filepath.Join(apkDir, "classes.dex")); err != nil {
		return fmt.Errorf("scanning java files: %w", err)
	}
	// signing
	if err := runCmd(
		java, "-jar",
		uber_signer, "--apks",
		filepath.Join("build", "unsigned_base.apk"),
		"--out", "dist",
	); err != nil {
		return err
	}

	return nil
}

func findFiles(ext string, skipDirs map[string]bool, dirs ...string) ([]string, error) {
	var files []string
	for _, dir := range dirs {
		if _, err := os.Stat(dir); os.IsNotExist(err) {
			continue
		}
		err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if skipDirs[d.Name()] {
					return filepath.SkipDir
				}
				return nil
			}
			if strings.HasSuffix(d.Name(), ext) {
				files = append(files, path)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return files, nil
}

// done with gemini, temporary
func injectDexIntoAPK(apkPath, dexPath string) error {
	srcReader, err := zip.OpenReader(apkPath)
	if err != nil {
		return fmt.Errorf("opening apk %s: %w", apkPath, err)
	}
	defer srcReader.Close()

	dexFile, err := os.Open(dexPath)
	if err != nil {
		return fmt.Errorf("opening dex %s: %w", dexPath, err)
	}
	defer dexFile.Close()

	dexInfo, err := dexFile.Stat()
	if err != nil {
		return fmt.Errorf("stat dex %s: %w", dexPath, err)
	}

	tmpPath := apkPath + ".tmp"
	tmpFile, err := os.Create(tmpPath)
	if err != nil {
		return fmt.Errorf("creating temp apk %s: %w", tmpPath, err)
	}

	cleanupTemp := func() {
		_ = tmpFile.Close()
		_ = os.Remove(tmpPath)
	}

	zipWriter := zip.NewWriter(tmpFile)

	for _, f := range srcReader.File {
		if f.Name == "classes.dex" {
			continue
		}
		if err := zipWriter.Copy(f); err != nil {
			_ = zipWriter.Close()
			cleanupTemp()
			return fmt.Errorf("copying entry %s: %w", f.Name, err)
		}
	}

	hdr, err := zip.FileInfoHeader(dexInfo)
	if err != nil {
		_ = zipWriter.Close()
		cleanupTemp()
		return fmt.Errorf("building dex header: %w", err)
	}
	hdr.Name = "classes.dex"
	hdr.Method = zip.Deflate

	dstEntry, err := zipWriter.CreateHeader(hdr)
	if err != nil {
		_ = zipWriter.Close()
		cleanupTemp()
		return fmt.Errorf("creating dex entry: %w", err)
	}

	if _, err := io.Copy(dstEntry, dexFile); err != nil {
		_ = zipWriter.Close()
		cleanupTemp()
		return fmt.Errorf("writing dex bytes: %w", err)
	}

	if err := zipWriter.Close(); err != nil {
		cleanupTemp()
		return fmt.Errorf("closing zip writer: %w", err)
	}
	if err := tmpFile.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("closing temp apk: %w", err)
	}
	if err := srcReader.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("closing source apk: %w", err)
	}

	if err := os.Rename(tmpPath, apkPath); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("replacing %s with temp apk: %w", apkPath, err)
	}

	return nil
}
