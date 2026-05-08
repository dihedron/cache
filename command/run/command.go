package run

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/storage/memory"
)

type Run struct {
	Host  string `short:"h" long:"host" description:"The host to bind the proxy to." optional:"true" default:"0.0.0.0"`
	Port  uint16 `short:"p" long:"port" description:"The port to bind the proxy to." optional:"true" default:"9999"`
	Index string `short:"i" long:"index" description:"The directory where indexes are stored." optional:"true" default:"./_test/index/"`
	Store string `short:"s" long:"store" description:"The directory where packages are stored." optional:"true" default:"./_test/store/"`
}

// Run implements the caching proxy server. It clones the https://github.com/version-fox/vfox-plugins
// repository and analyses one by one the files in the plugins/ subdirectory, each of which represents
// a supported runtime environment.
func (cmd *Run) Execute(args []string) error {

	slog.Debug("running run command")
	addr := fmt.Sprintf("%s:%d", cmd.Host, cmd.Port)
	slog.Info("starting cache server", "address", addr)

	repo, err := git.Clone(memory.NewStorage(), nil, &git.CloneOptions{
		URL:          "https://github.com/version-fox/vfox-plugins.git",
		SingleBranch: true,
		Depth:        1,
	})
	if err != nil {
		slog.Error("error cloning repository", "url", "https://github.com/version-fox/vfox-plugins.git", "error", err)
		return err
	}

	slog.Info("cloned repository", "url", "https://github.com/version-fox/vfox-plugins.git")

	// Get the HEAD reference (the current state of the default branch)
	ref, err := repo.Head()
	if err != nil {
		slog.Error("failed to get HEAD", "error", err)
		return err
	}

	// Get the commit object that HEAD points to
	commit, err := repo.CommitObject(ref.Hash())
	if err != nil {
		slog.Error("failed to get commit", "error", err)
		return err
	}

	// Extract the root tree from the commit
	root, err := commit.Tree()
	if err != nil {
		slog.Error("failed to get root tree", "error", err)
		return err
	}

	// Navigate to the specific subdirectory
	subtree, err := root.Tree("plugins")
	if err != nil {
		slog.Error("failed to find directory", "path", "plugins", "error", err)
		return err
	}

	// 6. Iterate through the entries (files and folders) in that directory
	fmt.Printf("\nContents of directory '%s':\n", "plugins")
	fmt.Println("------------------------------------------------")

	for _, entry := range subtree.Entries {
		// determine if the entry is a file or a directory
		if !entry.Mode.IsFile() {
			slog.Debug("skipping invalid object, expected file", "name", entry.Name, "mode", entry.Mode)
			continue
		}

		file, err := subtree.TreeEntryFile(&entry)
		if err != nil {
			slog.Error("error getting file object", "name", entry.Name, "error", err)
			continue
		}

		// read the contents into a string
		contents, err := file.Contents()
		if err != nil {
			slog.Error("error reading contents", "name", entry.Name, "error", err)
			continue
		}
		fmt.Printf("%s => %v\n", entry.Name, contents)

		if err := os.WriteFile(path.Join(cmd.Index, entry.Name), []byte(contents), 0644); err != nil {
			slog.Error("error writing file", "name", entry.Name, "error", err)
			continue
		}
		slog.Info("wrote file", "name", entry.Name)

		if entry.Name == "index.json" {
			slog.Debug("skipping index.json")
			continue
		}

		metadata := &Metadata{}

		if err := json.Unmarshal([]byte(contents), metadata); err != nil {
			slog.Error("error unmarshalling metadata", "error", err)
			return err
		}

		fmt.Printf("%s => %s\n", entry.Name, metadata.Name)

		fmt.Println("------------------------------------------------")
	}

	/*
		http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			// TODO: implement cache logic
			fmt.Fprintf(w, "Hello, World!")
		})

		if err := http.ListenAndServe(addr, nil); err != nil {
			slog.Error("error starting server", "error", err)
			return err
		}
	*/

	slog.Debug("run command done")
	return nil
}

type Mirror struct {
	Path   string `yaml:"path"`
	Prefix string `yaml:"prefix"`
}

type Configuration struct {
	Host string
	Port uint16
}

type Metadata struct {
	LegacyFilenames   []string `json:"legacyFilenames,omitempty" yaml:"legacyFilenames,omitempty"`
	Homepage          string   `json:"homepage,omitempty" yaml:"homepage,omitempty"`
	License           string   `json:"license,omitempty" yaml:"license,omitempty"`
	Notes             []string `json:"notes,omitempty" yaml:"notes,omitempty"`
	Description       string   `json:"description,omitempty" yaml:"description,omitempty"`
	DownloadURL       string   `json:"downloadUrl,omitempty" yaml:"downloadUrl,omitempty"`
	Name              string   `json:"name,omitempty" yaml:"name,omitempty"`
	Version           string   `json:"version,omitempty" yaml:"version,omitempty"`
	MinRuntimeVersion string   `json:"minRuntimeVersion,omitempty" yaml:"minRuntimeVersion,omitempty"`
	Sha256            string   `json:"sha256,omitempty" yaml:"sha256,omitempty"`
}
