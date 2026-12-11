# Shared body of the fake generators of Feature 017's tests (SC-007). Each
# fake named after a real program sources this file. It never runs the real
# program and needs no network.
#
# It appends to $AI_DEV_FAKE_LOG one line with the program and each argument
# in brackets, and one line with the working directory and the variables the
# catalog sets, then writes a small fixed tree like the real program's.
#
# $AI_DEV_FAKE_MODE switches a failure on; $AI_DEV_FAKE_MODE_ON limits it to
# one program (default: any):
#   exit3        exit with status 3
#   symlink      add a symbolic link to the output
#   dotgit       add sub/inner/.git
#   fifo         add a FIFO
#   big          add a 4096-byte file
#   sleep        sleep for a minute
#   prettierrc   write .prettierrc.json, which the harness also writes
#   constitution (specify) replace an existing constitution
#   escape       write $AI_DEV_FAKE_ESCAPE, outside the output
#   speckitfile  write .specify/templates/spec-template.md, which Spec Kit
#                also writes
#   readonly     leave a read-only directory holding a file, then exit 3
#   linkdir      (npm exec) create the project directory as a link to
#                $AI_DEV_FAKE_ESCAPE instead of a directory
#   linger       leave a background process that writes $AI_DEV_FAKE_LATE
#                a second later, then finish normally
#   lingersleep  the same, then sleep for a minute

program=$(basename "${AI_DEV_FAKE_SCRIPT:-$0}" .sh) # on Windows, the script is <program>.sh, run by fakeagent
log=${AI_DEV_FAKE_LOG:-/dev/null}
{
	printf '%s' "$program"
	for arg in "$@"; do printf ' [%s]' "$arg"; done
	printf '\n'
	printf '  cwd=%s NO_COLOR=%s UV_PYTHON_DOWNLOADS=%s npm_config_fund=%s\n' \
		"$(pwd -P)" "${NO_COLOR-}" "${UV_PYTHON_DOWNLOADS-}" "${npm_config_fund-}"
} >>"$log"

# $AI_DEV_FAKE_SAY makes every generator call print a line, as real ones do.
if [ -n "${AI_DEV_FAKE_SAY-}" ]; then
	printf 'fake %s output\n' "$program"
fi

mode=${AI_DEV_FAKE_MODE-}
if [ -n "${AI_DEV_FAKE_MODE_ON-}" ] && [ "$AI_DEV_FAKE_MODE_ON" != "$program" ]; then
	mode=
fi

case $mode in
linger | lingersleep)
	(
		sleep 1
		printf 'late\n' >"$AI_DEV_FAKE_LATE"
	) &
	;;
esac

case $mode in
readonly)
	mkdir -p ro
	: >ro/f
	chmod 555 ro
	exit 3
	;;
exit3) exit 3 ;;
sleep | lingersleep) exec sleep 60 ;;
esac

# last prints the last argument.
last() {
	for arg in "$@"; do :; done
	printf '%s' "$arg"
}

# value prints the value of the first "prefix<value>" argument.
value() {
	prefix=$1
	shift
	for arg in "$@"; do
		case $arg in "$prefix"*) printf '%s' "${arg#"$prefix"}"; return ;; esac
	done
}

# after prints the argument that follows the first "option" argument.
after() {
	option=$1
	shift
	while [ $# -gt 0 ]; do
		if [ "$1" = "$option" ]; then
			printf '%s' "${2-}"
			return
		fi
		shift
	done
}

out=.
case $program in
spring)
	out=$(last "$@")
	mkdir -p "$out/src/main/java" "$out/src/test/java"
	case $(value --type= "$@") in
	maven-project) printf '<project/>\n' >"$out/pom.xml" ;;
	*) printf 'plugins {}\n' >"$out/build.gradle.kts" ;;
	esac
	printf 'class App {}\n' >"$out/src/main/java/App.java"
	printf 'class AppTests {}\n' >"$out/src/test/java/AppTests.java"
	;;
gradle)
	if [ "${1-}" = init ]; then
		mkdir -p src/main/java src/test/java
		printf 'plugins {}\n' >build.gradle.kts
		printf 'rootProject.name = "%s"\n' "$(after --project-name "$@")" >settings.gradle.kts
		printf '#!/bin/sh\n' >gradlew
		chmod +x gradlew
		printf 'class App {}\n' >src/main/java/App.java
		printf 'class AppTest {}\n' >src/test/java/AppTest.java
	fi
	;;
mvn)
	out=$(value -DartifactId= "$@")
	mkdir -p "$out/src/main/java" "$out/src/test/java"
	printf '<project/>\n' >"$out/pom.xml"
	printf 'class App {}\n' >"$out/src/main/java/App.java"
	printf 'class AppTest {}\n' >"$out/src/test/java/AppTest.java"
	;;
go)
	case "${1-} ${2-}" in
	"mod init") printf 'module %s\n\ngo 1.27\n' "$3" >go.mod ;;
	"mod edit") printf 'module edited\n\ngo %s\n' "$(value -go= "$@")" >go.mod ;;
	"version ") printf 'go version go1.27.4 fake\n' ;;
	esac
	;;
uv)
	case "${1-} ${2-}" in
	init*)
		printf '[project]\nname = "%s"\n' "$(after --name "$@")" >pyproject.toml
		case " $* " in *" --app "*) printf 'print("hello")\n' >main.py ;; esac
		;;
	add*) printf '# added: %s\n' "$*" >>pyproject.toml ;;
	"python find") printf '/usr/bin/python%s\n' "${3-}" ;;
	esac
	;;
uvx)
	pkg=$(after startproject "$@")
	mkdir -p "$pkg"
	printf '#!/usr/bin/env python\n' >manage.py
	: >"$pkg/__init__.py"
	printf 'DEBUG = True\n' >"$pkg/settings.py"
	;;
npm)
	if [ "${1-}" = exec ]; then
		out=$(after create-vite "$@")
		if [ "$mode" = linkdir ]; then
			ln -s "$AI_DEV_FAKE_ESCAPE" "$out"
			exit 0
		fi
		mkdir -p "$out/src"
		# create-vite names the package after the directory it creates.
		printf '{"name":"%s","scripts":{"build":"vite build"}}\n' "$(basename "$out")" >"$out/package.json"
		printf '<!doctype html>\n' >"$out/index.html"
		ext=js
		case $(after --template "$@") in *-ts) ext=ts ;; esac
		printf 'export {}\n' >"$out/src/main.$ext"
	fi
	;;
specify)
	mkdir -p .specify/memory .specify/templates
	case "${1-}" in
	init)
		if [ ! -e .specify/memory/constitution.md ]; then
			printf '# [PROJECT_NAME] Constitution\n' >.specify/memory/constitution.md
		elif [ "$mode" = constitution ]; then
			printf '# Replaced\n' >.specify/memory/constitution.md
		fi
		printf 'template\n' >.specify/templates/spec-template.md
		;;
	integration)
		mkdir -p .specify/integrations
		printf '%s\n' "${3-}" >".specify/integrations/${3-}"
		;;
	esac
	;;
java)
	printf 'openjdk version "25" fake\n' >&2
	;;
node)
	printf 'v24.21.0\n'
	;;
esac

case $mode in
symlink) ln -s /etc/hosts "$out/link" ;;
dotgit) mkdir -p "$out/sub/inner/.git" ;;
fifo) mkfifo "$out/fifo" ;;
big) head -c 4096 /dev/zero >"$out/big.bin" ;;
prettierrc) printf '{}\n' >"$out/.prettierrc.json" ;;
escape) printf 'escaped\n' >"$AI_DEV_FAKE_ESCAPE" ;;
speckitfile)
	mkdir -p "$out/.specify/templates"
	printf 'generated\n' >"$out/.specify/templates/spec-template.md"
	;;
esac
exit 0
