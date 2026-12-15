package app

import (
	"fmt"
	"io"
	"strconv"
	"strings"
)

const completionUsage = "Usage: ai-dev completion bash|zsh|powershell"

// RunCompletion writes the static completion script for one shell
// (F010-FR-006).
func RunCompletion(args []string, stdout, stderr io.Writer) int {
	if len(args) != 1 || (args[0] != "bash" && args[0] != "zsh" && args[0] != "powershell") {
		fmt.Fprintln(stderr, completionUsage)
		return 2
	}
	script := completionScript(args[0])
	if _, err := io.WriteString(stdout, script); err != nil {
		fmt.Fprintf(stderr, "write completion: %v\n", err)
		return 2
	}
	return 0
}

// completionScript renders a script from the catalog only (F010-FR-008).
// Both shells share one body: zsh runs it with ksharrays, so arrays are
// indexed from 0 as in bash, and only offering words and file names
// differs. The body uses only shell builtins and needs bash 3.2 or zsh 5.
func completionScript(shell string) string {
	if shell == "powershell" {
		return powershellCompletionScript()
	}
	var b strings.Builder
	if shell == "zsh" {
		b.WriteString("#compdef ai-dev\n")
	}
	fmt.Fprintf(&b, "# %s completion for ai-dev, written by \"ai-dev completion %s\".\n", shell, shell)
	b.WriteString("# It is static: completing runs no program and reads no file contents.\n\n")
	writeCompletionTables(&b)
	b.WriteString(completionBody)
	if shell == "zsh" {
		b.WriteString(zshEntry)
	} else {
		b.WriteString(bashEntry)
	}
	return b.String()
}

// writeCompletionTables renders the catalog as shell case statements that
// set _ai_dev_r. Every embedded word is shell-safe, which a catalog test
// enforces, so no quoting is needed inside the lists.
func writeCompletionTables(b *strings.Builder) {
	table := func(name, comment string, rows [][2]string) {
		fmt.Fprintf(b, "# %s\n%s() {\n\tcase \"$1\" in\n", comment, name)
		for _, row := range rows {
			fmt.Fprintf(b, "\t\"%s\") _ai_dev_r=\"%s\" ;;\n", row[0], row[1])
		}
		b.WriteString("\t*) _ai_dev_r=\"\" ;;\n\tesac\n}\n\n")
	}
	var paths, children, options, values, args, after [][2]string
	children = append(children, [2]string{"", childWords(nil)})
	for _, spec := range catalog {
		path := strings.Join(spec.path, " ")
		paths = append(paths, [2]string{path, "y"})
		if words := childWords(spec.path); words != "" {
			children = append(children, [2]string{path, words})
		}
		names := []string{}
		for _, option := range spec.options {
			names = append(names, "--"+option.name)
			switch {
			case len(option.values) > 0:
				values = append(values, [2]string{path + " --" + option.name, "v " + strings.Join(option.values, " ")})
			case option.file:
				values = append(values, [2]string{path + " --" + option.name, "f"})
			case option.value != "":
				values = append(values, [2]string{path + " --" + option.name, "t"})
			}
		}
		options = append(options, [2]string{path, strings.Join(append(names, "--help"), " ")})
		for i, arg := range spec.args {
			if len(arg.values) > 0 {
				args = append(args, [2]string{path + " " + strconv.Itoa(i), strings.Join(arg.values, " ")})
			}
		}
		if len(spec.args) > 0 && spec.args[0].file {
			after = append(after, [2]string{path, "f"})
		}
	}
	table("_ai_dev_is_path", "Catalog paths.", paths)
	table("_ai_dev_children", "The next words of each path.", children)
	table("_ai_dev_options", "The options of each path.", options)
	table("_ai_dev_value", "Options that take a value: v (fixed values), f (a file) or t (free text).", values)
	table("_ai_dev_arg", "Fixed values of positional arguments, by path and index.", args)
	table("_ai_dev_after", "Paths whose first word after -- is a file (f).", after)
}

func childWords(path []string) string {
	var words []string
	if path == nil {
		for _, spec := range catalog {
			if len(spec.path) == 1 {
				words = append(words, spec.path[0])
			}
		}
	} else {
		for _, child := range children(path) {
			words = append(words, child.path[len(child.path)-1])
		}
	}
	return strings.Join(words, " ")
}

// completionBody reads the words in w and the cursor index in cw, which
// the shell entry function sets, and offers candidates through
// _ai_dev_offer and _ai_dev_files.
const completionBody = `# Complete the word at index cw of w.
_ai_dev_run() {
	local cmdpath sub list i n opts prev
	_ai_dev_cur="${w[cw]}"
	prev=""
	if [ "$cw" -gt 1 ]; then prev="${w[cw-1]}"; fi
	# The longest catalog path among the words before the cursor.
	cmdpath=""
	i=1
	while [ "$i" -lt "$cw" ] && _ai_dev_is_path "${cmdpath:+$cmdpath }${w[i]}" && [ -n "$_ai_dev_r" ]; do
		cmdpath="${cmdpath:+$cmdpath }${w[i]}"
		i=$((i + 1))
	done
	# help takes a catalog path as its argument.
	if [ "$cmdpath" = "help" ]; then
		sub=""
		while [ "$i" -lt "$cw" ]; do
			_ai_dev_is_path "${sub:+$sub }${w[i]}"
			if [ -z "$_ai_dev_r" ]; then return 0; fi
			sub="${sub:+$sub }${w[i]}"
			i=$((i + 1))
		done
		_ai_dev_children "$sub"
		_ai_dev_offer "$_ai_dev_r"
		return 0
	fi
	# Count the positional arguments typed after the path, and note
	# whether an option was: the router dispatches subcommands only on the
	# word right after a group.
	n=0
	opts=0
	while [ "$i" -lt "$cw" ]; do
		case "${w[i]}" in
		--)
			# Only a file argument completes after "--", and only the
			# first word after it.
			_ai_dev_after "$cmdpath"
			if [ "$_ai_dev_r" = f ] && [ "$i" -eq $((cw - 1)) ]; then _ai_dev_files; fi
			return 0
			;;
		--*=*) opts=1 ;;
		-*)
			opts=1
			_ai_dev_value "$cmdpath ${w[i]}"
			if [ -n "$_ai_dev_r" ]; then i=$((i + 1)); fi
			;;
		*) n=$((n + 1)) ;;
		esac
		i=$((i + 1))
	done
	# The value of an option.
	case "$prev" in
	-*)
		_ai_dev_value "$cmdpath $prev"
		case "$_ai_dev_r" in
		f) _ai_dev_files; return 0 ;;
		t) return 0 ;;
		v\ *) _ai_dev_offer "${_ai_dev_r#v }"; return 0 ;;
		esac
		;;
	esac
	case "$_ai_dev_cur" in
	-*)
		_ai_dev_options "$cmdpath"
		_ai_dev_offer "$_ai_dev_r"
		return 0
		;;
	esac
	list=""
	if [ "$n" -eq 0 ] && [ "$opts" -eq 0 ]; then
		_ai_dev_children "$cmdpath"
		list="$_ai_dev_r"
	fi
	if [ -n "$cmdpath" ]; then
		_ai_dev_arg "$cmdpath $n"
		list="$list $_ai_dev_r"
	fi
	_ai_dev_offer "$list"
}

`

const bashEntry = `_ai_dev_offer() {
	COMPREPLY=($(compgen -W "$1" -- "$_ai_dev_cur"))
}

# File names are read one per line, so they are never split or globbed.
_ai_dev_files() {
	local f
	COMPREPLY=()
	while IFS= read -r f; do
		if [ -n "$f" ]; then COMPREPLY[${#COMPREPLY[@]}]="$f"; fi
	done <<_AI_DEV_FILES_
$(compgen -f -- "$_ai_dev_cur")
_AI_DEV_FILES_
}

# bash 4 and later split --option=value into "--option", "=" and "value"
# (COMP_WORDBREAKS); bash 3.2 does not. The words before the cursor are
# joined back, and a value typed after "=" completes as that option's value.
# An option value can itself hold "=" (setup apply --role ROLE=AGENT): it is
# joined the same way, and the candidates drop the "ROLE=" already on the
# line, because bash replaces only the part after the last "=".
_ai_dev_option() {
	[ "${1#-}" != "$1" ]
}

_ai_dev() {
	local -a w
	local cw i n word strip pending _ai_dev_cur _ai_dev_r
	i=0
	n=0
	strip=""
	pending=0
	while [ "$i" -lt "$COMP_CWORD" ]; do
		word="${COMP_WORDS[i]}"
		if [ "$word" = "=" ] && [ "$n" -gt 0 ] && { _ai_dev_option "${w[n-1]}" || { [ "$n" -gt 1 ] && _ai_dev_option "${w[n-2]}"; }; }; then
			if [ "$((i + 1))" -lt "$COMP_CWORD" ]; then
				w[n-1]="${w[n-1]}=${COMP_WORDS[i+1]}"
				i=$((i + 2))
			else
				pending=1
				i=$((i + 1))
			fi
			continue
		fi
		w[n]="$word"
		n=$((n + 1))
		i=$((i + 1))
	done
	word="${COMP_WORDS[COMP_CWORD]}"
	if [ "$word" = "=" ] && [ "$n" -gt 0 ]; then
		if _ai_dev_option "${w[n-1]}"; then
			case "${w[n-1]}" in
			--*=*) pending=1 ;;
			esac
			word=""
		elif [ "$n" -gt 1 ] && _ai_dev_option "${w[n-2]}"; then
			pending=1
			word=""
		fi
	fi
	if [ "$pending" -eq 1 ]; then
		case "${w[n-1]}" in
		--*=*)
			# --option=ROLE= and a value after it: the option alone, and
			# the value completes with its ROLE= prefix.
			strip="${w[n-1]#*=}="
			w[n-1]="${w[n-1]%%=*}"
			word="$strip$word"
			;;
		-*) ;;
		*)
			n=$((n - 1))
			strip="${w[n]}="
			word="$strip$word"
			;;
		esac
	fi
	# bash 3.2 keeps --option=value and ROLE=AGENT as one word, but readline
	# still replaces only the text after the last "=" in COMP_WORDBREAKS:
	# split the option off, and drop what precedes that "=" from candidates.
	case "$COMP_WORDBREAKS" in
	*=*)
		case "$word" in
		--*=*)
			w[n]="${word%%=*}"
			n=$((n + 1))
			word="${word#*=}"
			;;
		esac
		case "$word" in
		*=*) if [ -z "$strip" ]; then strip="${word%"${word##*=}"}"; fi ;;
		esac
		;;
	esac
	w[n]="$word"
	cw=$n
	COMPREPLY=()
	_ai_dev_run
	if [ -n "$strip" ]; then
		i=0
		while [ "$i" -lt "${#COMPREPLY[@]}" ]; do
			COMPREPLY[i]="${COMPREPLY[i]#"$strip"}"
			i=$((i + 1))
		done
	fi
}

complete -o filenames -F _ai_dev ai-dev
`

const zshEntry = `_ai_dev_offer() {
	compadd -- ${=1}
}

# _files expects zsh's own 1-based arrays.
_ai_dev_files() {
	setopt localoptions noksharrays
	_files
}

_ai_dev() {
	setopt localoptions ksharrays
	local -a w
	local cw _ai_dev_cur _ai_dev_r
	w=("${words[@]}")
	cw=$((CURRENT - 1))
	_ai_dev_run
}

if [[ ${zsh_eval_context[-1]} == loadautofunc ]]; then
	_ai_dev "$@"
else
	compdef _ai_dev ai-dev
fi
`

// powershellCompletionScript renders the PowerShell completion (F020-FR-013,
// research R-14): the same catalog as hashtables and the same logic as
// completionBody, for Windows PowerShell 5.1 and PowerShell 7. Every
// embedded word is shell-safe (a catalog test enforces it), so single
// quotes need no escaping. Where bash offers file names, PowerShell's own
// file completion applies.
func powershellCompletionScript() string {
	var b strings.Builder
	b.WriteString("# powershell completion for ai-dev, written by \"ai-dev completion powershell\".\n")
	b.WriteString("# It is static: completing runs no program and reads no file contents.\n")
	b.WriteString("# Load it with: ai-dev completion powershell | Out-String | Invoke-Expression\n\n")
	b.WriteString("Register-ArgumentCompleter -Native -CommandName ai-dev, ai-dev.exe -ScriptBlock {\n")
	b.WriteString("\tparam($wordToComplete, $commandAst, $cursorPosition)\n")
	table := func(name string, rows [][2]string) {
		fmt.Fprintf(&b, "\t$%s = @{\n", name)
		for _, row := range rows {
			fmt.Fprintf(&b, "\t\t'%s' = '%s'\n", row[0], row[1])
		}
		b.WriteString("\t}\n")
	}
	var paths, children, options, values, args, after [][2]string
	children = append(children, [2]string{"", childWords(nil)})
	for _, spec := range catalog {
		path := strings.Join(spec.path, " ")
		paths = append(paths, [2]string{path, "y"})
		if words := childWords(spec.path); words != "" {
			children = append(children, [2]string{path, words})
		}
		names := []string{}
		for _, option := range spec.options {
			names = append(names, "--"+option.name)
			switch {
			case len(option.values) > 0:
				values = append(values, [2]string{path + " --" + option.name, "v " + strings.Join(option.values, " ")})
			case option.file:
				values = append(values, [2]string{path + " --" + option.name, "f"})
			case option.value != "":
				values = append(values, [2]string{path + " --" + option.name, "t"})
			}
		}
		options = append(options, [2]string{path, strings.Join(append(names, "--help"), " ")})
		for i, arg := range spec.args {
			if len(arg.values) > 0 {
				args = append(args, [2]string{path + " " + strconv.Itoa(i), strings.Join(arg.values, " ")})
			}
		}
		if len(spec.args) > 0 && spec.args[0].file {
			after = append(after, [2]string{path, "f"})
		}
	}
	table("paths", paths)
	table("children", children)
	table("options", options)
	table("values", values)
	table("arguments", args)
	table("after", after)
	b.WriteString(powershellCompletionBody)
	return b.String()
}

const powershellCompletionBody = `	# The words before the cursor, and the one being completed.
	$w = @($commandAst.CommandElements | Where-Object { $_.Extent.EndOffset -lt $cursorPosition } | ForEach-Object { $_.Extent.Text })
	$w += $wordToComplete
	$cw = $w.Count - 1
	$offer = {
		param($list)
		@($list -split ' ' | Where-Object { $_ -ne '' -and $_ -like "$wordToComplete*" } | Sort-Object -Unique) | ForEach-Object {
			[System.Management.Automation.CompletionResult]::new($_, $_, 'ParameterValue', $_)
		}
	}
	$join = { param($a, $b) if ($a) { "$a $b" } else { $b } }
	# The longest catalog path among the words before the cursor.
	$cmdpath = ''
	$i = 1
	while ($i -lt $cw -and $paths.ContainsKey((& $join $cmdpath $w[$i]))) {
		$cmdpath = & $join $cmdpath $w[$i]
		$i++
	}
	# help takes a catalog path as its argument.
	if ($cmdpath -eq 'help') {
		$sub = ''
		while ($i -lt $cw) {
			if (-not $paths.ContainsKey((& $join $sub $w[$i]))) { return }
			$sub = & $join $sub $w[$i]
			$i++
		}
		return & $offer $children[$sub]
	}
	$n = 0
	$opts = $false
	while ($i -lt $cw) {
		$word = $w[$i]
		if ($word -eq '--') {
			# A file argument after "--" uses PowerShell's file completion.
			return
		} elseif ($word -like '--*=*') {
			$opts = $true
		} elseif ($word -like '-*') {
			$opts = $true
			if ($values.ContainsKey("$cmdpath $word")) { $i++ }
		} else {
			$n++
		}
		$i++
	}
	# The value of an option.
	$prev = if ($cw -gt 1) { $w[$cw - 1] } else { '' }
	if ($prev -like '-*' -and $values.ContainsKey("$cmdpath $prev")) {
		$value = $values["$cmdpath $prev"]
		if ($value -like 'v *') { return & $offer $value.Substring(2) }
		return
	}
	if ($wordToComplete -like '-*') {
		return & $offer $options[$cmdpath]
	}
	$list = ''
	if ($n -eq 0 -and -not $opts) { $list = $children[$cmdpath] }
	if ($cmdpath -and $arguments.ContainsKey("$cmdpath $n")) { $list = "$list " + $arguments["$cmdpath $n"] }
	& $offer $list
}
`
