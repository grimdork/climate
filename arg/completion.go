package arg

import (
	"sort"
	"strings"
	"text/template"

	"github.com/grimdork/climate/str"
)

// CompList is a list of commands with their options.
type CompList struct {
	// AppName for references.
	AppName string
	// SafeAppName is AppName sanitized for use in shell identifiers.
	SafeAppName string
	// Options for the main program.
	Options []CompOpt
	// Commands and their options.
	Commands []CompCmd
}

// CompCmd is a completion for a tool command.
type CompCmd struct {
	// Name of the command.
	Name string
	// SafeName is Name sanitized for use in shell identifiers.
	SafeName string
	// Options list.
	Options []CompOpt
}

// CompOpt is a completion option.
type CompOpt struct {
	// Name of the option.
	Name string
}

// Completions returns a string containing the completion script.
func (opt *Options) Completions() (string, error) {
	buf := str.NewStringer()
	tpl := template.New("")
	tpl = tpl.Delims("##", "@@")
	tpl, err := tpl.Parse(script)
	if err != nil {
		return "", err
	}

	cl := &CompList{
		AppName:     opt.appname,
		SafeAppName: sanitizeShellIdent(opt.appname),
	}
	for _, o := range opt.short {
		cl.Options = append(cl.Options, CompOpt{Name: "-" + o.ShortName})
	}

	for _, o := range opt.long {
		cl.Options = append(cl.Options, CompOpt{Name: "--" + o.LongName})
	}
	sort.Slice(cl.Options, func(i, j int) bool {
		return cl.Options[i].Name < cl.Options[j].Name
	})

	for _, c := range opt.commands {
		cmd := CompCmd{
			Name:     c.Name,
			SafeName: sanitizeShellIdent(c.Name),
		}
		if c.Options != nil {
			for _, o := range c.Options.short {
				cmd.Options = append(cmd.Options, CompOpt{Name: "-" + o.ShortName})
			}

			for _, o := range c.Options.long {
				cmd.Options = append(cmd.Options, CompOpt{Name: "--" + o.LongName})
			}
			sort.Slice(cmd.Options, func(i, j int) bool {
				return cmd.Options[i].Name < cmd.Options[j].Name
			})
		}
		cl.Commands = append(cl.Commands, cmd)
	}
	sort.Slice(cl.Commands, func(i, j int) bool {
		return cl.Commands[i].Name < cl.Commands[j].Name
	})

	err = tpl.Execute(buf, cl)
	if err != nil {
		return "", err
	}

	return buf.String(), nil
}

func sanitizeShellIdent(s string) string {
	if s == "" {
		return "_"
	}
	var b strings.Builder
	for i, r := range s {
		isAlpha := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || r == '_'
		isDigit := r >= '0' && r <= '9'
		if i == 0 && isDigit {
			b.WriteByte('_')
		}
		if isAlpha || isDigit {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	return b.String()
}

const script = `#!/usr/bin/env bash
options="## range .Options @@## .Name @@ ##end@@"
tools="## range .Commands@@ ## .Name @@ ##end@@"
##range .Commands@@## .SafeName @@_opt="##range .Options@@## .Name @@ ##end@@"
##end@@

hasword() {
	word=$1
	shift
	args="$@"
	for w in $args; do
		if [ "$word" = "$w" ]; then
			echo 1
			return 0
		fi
	done

	echo 0
}

complete_files() {
	_compopt_o_filenames
	COMPREPLY+=( $( compgen -f -- "$cur" ) $( compgen -d -- "$cur" ) )
}

_## .SafeAppName @@() {
	COMPREPLY=()
	local cur prev
	_get_comp_words_by_ref cur prev

	if [ ${COMP_CWORD} -eq 1 ]; then
		if [[ ${cur} == -* ]]; then
			COMPREPLY=( $(compgen -W "${options}" -- $cur) )
			return 0
		fi

		if [[ ${tools} == "" ]]; then
			complete_files
			return 0
		fi

		COMPREPLY=( $(compgen -W "${tools}" -- $cur) )
		return 0
	fi

	if [[ ${cur} == -* ]]; then
		case ${prev} in
##range .Commands@@			"## .Name @@")
				COMPREPLY=( $(compgen -W "${## .SafeName @@_opt}" -- $cur) )
				return 0
				;;
##end@@			*)
##range .Commands@@				if [ $(hasword ${prev} ${## .SafeName @@_opt}) == "1" ]; then
					COMPREPLY=( $(compgen -W "${## .SafeName @@_opt}" -- $cur) )
					return 0
				fi
##end@@
				if [[ $(hasword ${prev} ${options}) == "1" ]]; then
					COMPREPLY=( $(compgen -W "${options}" -- $cur) )
					return 0
				fi
				;;
		esac
	fi

	if [[ $(hasword ${prev} ${options}) == "1" ]]; then
		if [[ ${tools} == "" ]]; then
			complete_files
			return 0
		fi

		COMPREPLY=( $(compgen -W "${tools}" -- $cur) )
		return 0
	fi

	complete_files
	return 0
}

complete -F _## .SafeAppName @@ ## .AppName @@
`
