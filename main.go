package main

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/arbourd/git-open/open"
)

// Version is set via -ldflags at build time.
var Version = "dev"

const usage = `Usage: git-open [options] [path|commit|pr]

Open a repository, file, folder, commit, pull request, or issue in the browser.

Arguments:
  path|commit|pr  A file, folder, commit hash, or pull request number
                  Files accept a :line or :start-end suffix
                  The default is the repository root

Options:
      --path <path>        Open a file or folder (accepts :line or :start-end)
      --commit <sha>       Open a commit by hash
      --pr, --mr <number>  Open a pull request by number
      --issue <number>     Open an issue by number
  -r, --ref <ref>          Open at a branch, tag, or commit instead of the current branch
  -R, --remote <name>      Use the named remote instead of the default
  -n, --no-browser         Print the URL instead of opening it
  -h, --help               Show this help message
  -v, --version            Show version`

func main() {
	opts, err := processArgs(os.Args[1:], os.Stdout)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %s\n", err)
		os.Exit(1)
	}
	if opts.done {
		return
	}

	url, err := open.GetURL(opts.arg, opts.target, opts.ref, opts.remote)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %s\n", err)
		os.Exit(1)
	}

	if opts.noBrowser {
		if _, err := fmt.Println(url); err != nil {
			fmt.Fprintf(os.Stderr, "error: %s\n", err)
			os.Exit(1)
		}
		return
	}

	fmt.Printf("Opening %s in your browser.\n", url)
	err = open.InBrowser(url)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: unable to open in browser: %s\n", err)
		os.Exit(1)
	}
}

type options struct {
	arg       string
	target    open.Type
	ref       string
	remote    string
	noBrowser bool
	done      bool // help or version was requested
}

// processArgs parses args and handles help or version flags before ordinary validation.
// Arguments after "--" are positional.
func processArgs(args []string, stdout io.Writer) (options, error) {
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			break
		}
		switch a {
		case "--path", "--commit", "--pr", "--mr", "--issue", "-r", "--ref", "-R", "--remote":
			// Skip the value so it cannot trigger help or version.
			if i+1 < len(args) && args[i+1] != "--" {
				i++
			}
		case "-h", "--help":
			_, err := fmt.Fprintln(stdout, usage)
			return options{done: true}, err
		case "-v", "--version":
			_, err := fmt.Fprintf(stdout, "git-open %s\n", Version)
			return options{done: true}, err
		}
	}

	var opts options
	var err error
	positional := false
	count := 0
	for i := 0; i < len(args); i++ {
		a := args[i]
		name, _, _ := strings.Cut(a, "=")
		arg, target := a, open.Auto
		switch {
		case positional || !strings.HasPrefix(a, "-"):
		case name == "--path":
			target = open.Path
			if arg, err = optionValue(args, &i); err != nil {
				return options{}, err
			}
		case name == "--commit":
			target = open.Commit
			if arg, err = optionValue(args, &i); err != nil {
				return options{}, err
			}
		case name == "--pr" || name == "--mr":
			target = open.PullRequest
			if arg, err = optionValue(args, &i); err != nil {
				return options{}, err
			}
		case name == "--issue":
			target = open.Issue
			if arg, err = optionValue(args, &i); err != nil {
				return options{}, err
			}
		case a == "--":
			positional = true
			continue
		case a == "-r" || name == "--ref":
			if opts.ref, err = optionValue(args, &i); err != nil {
				return options{}, err
			}
			continue
		case a == "-R" || name == "--remote":
			if opts.remote, err = optionValue(args, &i); err != nil {
				return options{}, err
			}
			continue
		case a == "-n" || a == "--no-browser":
			opts.noBrowser = true
			continue
		default:
			return options{}, fmt.Errorf("unknown option %q\n\n%s", a, usage)
		}
		if count++; count > 1 {
			return options{}, fmt.Errorf("too many targets: %q\n\n%s", a, usage)
		}
		opts.arg, opts.target = arg, target
	}
	return opts, nil
}

// optionValue reads the value from "--name=value" or advances *i to the next argument.
// Empty values and values starting with "-" are treated as missing.
func optionValue(args []string, i *int) (string, error) {
	name, value, hasValue := strings.Cut(args[*i], "=")
	if !hasValue && *i+1 < len(args) {
		*i++
		value = args[*i]
	}
	if value == "" || strings.HasPrefix(value, "-") {
		return "", fmt.Errorf("option %q requires a value\n\n%s", name, usage)
	}
	return value, nil
}
