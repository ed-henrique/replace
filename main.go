package main

import (
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
)

type replaceOptions struct {
	isRegex        bool
	isDryRun       bool
	searchPattern  string
	replacePattern string
	path           string
}

type replacer struct {
	options       *replaceOptions
	searchPattern *regexp.Regexp
	isDir         bool

	// TODO: turn options.path into two separate fields, fileSystem (fs.FS) and
	// fileName (string), making testing easier.
}

func newReplacer(options *replaceOptions) (*replacer, error) {
	var (
		r   replacer
		err error
	)

	if !options.isRegex {
		options.searchPattern = regexp.QuoteMeta(options.searchPattern)
	}

	r.searchPattern, err = regexp.Compile(options.searchPattern)
	if err != nil {
		return nil, err
	}

	pathInfo, err := os.Stat(options.path)
	if err != nil {
		return nil, err
	}

	r.isDir = pathInfo.IsDir()
	r.options = options

	return &r, nil
}

func (r *replacer) handleFile(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}

	permissions := info.Mode().Perm()
	fileContent, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	if r.options.isDryRun {
		if r.searchPattern.Match(fileContent) {
			fmt.Println(path)
		}

		return nil
	}
	newFileContent := r.searchPattern.ReplaceAll(fileContent, []byte(r.options.replacePattern))

	err = os.WriteFile(path, newFileContent, permissions)
	if err != nil {
		return err
	}

	return nil
}

func (r *replacer) handleDir(path string, d fs.DirEntry, err error) error {
	// Handle errors during the walk
	if err != nil {
		return err
	}

	// Handle directories
	if d.IsDir() {
		return nil
	}

	err = r.handleFile(path)
	if err != nil {
		return err
	}

	return nil
}

func (r *replacer) replace() error {
	if r.isDir {
		return filepath.WalkDir(r.options.path, r.handleDir)
	}

	return r.handleFile(r.options.path)
}

func main() {
	options := &replaceOptions{}

	// Set up flags
	flag.BoolVar(&options.isRegex, "regex", false, "pattern is regex")
	flag.BoolVar(&options.isDryRun, "dry-run", false, "shows the lines that will be up for replacement")
	flag.Parse()

	// Parse args
	args := flag.Args()

	// TODO: check number of args, args order, etc.

	options.searchPattern = args[0]
	options.replacePattern = args[1]
	options.path = args[2]

	r, err := newReplacer(options)
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}

	if err := r.replace(); err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
}
