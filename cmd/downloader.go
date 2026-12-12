package cmd

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

type Tools struct {
	Aapt2      [2]string `json:"aapt2"`
	R8         [2]string `json:"r8"`
	UberSigner [2]string `json:"uber_signer"`
	Android    [2]string `json:"android"`
}

type ToolEntry struct {
	Linux   Tools `json:"linux,omitempty"`
	Windows Tools `json:"windows,omitempty"`
}

type Config struct {
	Tools ToolEntry `json:"tools"`
}

var lt Tools

var download = &cobra.Command{
	Use:   "download",
	Short: "Installs the necessary tools needed to compile the apk",
	Run: func(cmd *cobra.Command, args []string) {
		linkResolution()
		tool_downloader()
	},
}

func linkResolution() {
	linklist := Config{}
	err := json.Unmarshal(Manifest, &linklist)
	if err != nil {
		panic(err)
	}
	lt = linklist.Tools.Linux
	lt.Android[0] = strings.ReplaceAll(lt.Android[0], "%v", ver)
}

func init() {
	rootCmd.AddCommand(download)
}

func tool_downloader() {
	if err := os.MkdirAll(home, 0o755); err != nil {
		panic(err)
	}
	os.Mkdir(filepath.Join(home, strings.ReplaceAll("android-%v", "%v", ver)), 0o755)

	aap2_downloader()
	p8jar_downloader()
	android_jar_downloader()
	apksigner_jar_downloader()
}

/*
dove si trova cosa:

~/.cache/android-sdk  --- l'ho chiamato home, usa solo quello in caso lo cambio

*/

func aap2_downloader() {
	if err := downloadFile("/tmp/aapt2.zip", lt.Aapt2[0]); err != nil {
		fmt.Println("--- Aapt2 failed to download check panic ---")
		panic(err)
	}
	Unzip("/tmp/aapt2.zip", home)
	os.Chmod(filepath.Join(home, "aapt2"), 0o755)
	os.Remove("/tmp/aapt2.zip")

}

func p8jar_downloader() {
	if err := downloadFile(filepath.Join(home, lt.R8[1]), lt.R8[0]); err != nil {
		fmt.Println("--- R8 failed to download check panic ---")
		panic(err)
	}
}

func android_jar_downloader() {
	if err := downloadFile(filepath.Join(home, strings.ReplaceAll("android-%v", "%v", ver), lt.Android[1]), lt.Android[0]); err != nil {
		fmt.Println("--- android apiss failed to download check panic ---")
		panic(err)
	}
}

func apksigner_jar_downloader() {
	if err := downloadFile(filepath.Join(home, lt.UberSigner[1]), lt.UberSigner[0]); err != nil {
		fmt.Println("--- UberSigner failed to download check panic ---")
		panic(err)
	}
}

func downloadFile(filepath string, url string) (err error) {
	fmt.Println("downloading: " + url + " in " + filepath)
	out, err := os.Create(filepath)
	if err != nil {
		return err
	}
	defer out.Close()

	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	_, err = io.Copy(out, resp.Body)
	if err != nil {
		return err
	}
	return nil
}

// Source - https://stackoverflow.com/a/24792688
// Posted by Astockwell, modified by community. See post 'Timeline' for change history
// Retrieved 2026-12-03, License - CC BY-SA 4.0

func Unzip(src, dest string) error {
	r, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer func() {
		if err := r.Close(); err != nil {
			panic(err)
		}
	}()

	os.MkdirAll(dest, 0755)

	extractAndWriteFile := func(f *zip.File) error {
		rc, err := f.Open()
		if err != nil {
			return err
		}
		defer func() {
			if err := rc.Close(); err != nil {
				panic(err)
			}
		}()

		path := filepath.Join(dest, f.Name)

		if !strings.HasPrefix(path, filepath.Clean(dest)+string(os.PathSeparator)) {
			return fmt.Errorf("illegal file path: %s", path)
		}

		if f.FileInfo().IsDir() {
			os.MkdirAll(path, f.Mode())
		} else {
			os.MkdirAll(filepath.Dir(path), f.Mode())
			f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, f.Mode())
			if err != nil {
				return err
			}
			defer func() {
				if err := f.Close(); err != nil {
					panic(err)
				}
			}()

			_, err = io.Copy(f, rc)
			if err != nil {
				return err
			}
		}
		return nil
	}

	for _, f := range r.File {
		err := extractAndWriteFile(f)
		if err != nil {
			return err
		}
	}

	return nil
}

/*
TODO:

troppi usi panic, cambia su err pero sta attento

nomi hard coded ora sono ok ma diventeranno un pericolo | done

aggiungi per windows


*/
