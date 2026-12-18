set -eu

cd "$(dirname "$0")/.."

work="$PWD/tmp/screenshots"
xdg="$work/xdg"
demo="$work/demo"
bin="$PWD/tmp/oc-logline"
out="$PWD/docs/screenshots"
esc=$(printf '\033')

rm -rf "$work"
mkdir -p "$xdg/opencode" "$demo/northwind-api" "$demo/lumen-web" "$demo/atlas-cli" "$demo/harbor-docs" "$out"

go build -o "$bin" .
sed "s|__DEMO__|$demo|g" scripts/screenshots-seed.sql | sqlite3 "$xdg/opencode/opencode.db"

capture() {
	name=$1
	shift
	(
		cd "$demo/northwind-api"
		script -q /dev/null sh -c 'stty cols 150; exec "$@"' sh env XDG_DATA_HOME="$xdg" "$bin" --oneline --graph --no-pager "$@" </dev/null
	) | tr -d '\r\010' | sed -e '1s/^\^D//' -e "s/$esc\[2m/$esc[90m/g" >"$work/$name.ans"
	freeze "$work/$name.ans" -o "$out/$name.png" --language ansi -c full --font.ligatures --theme dracula
}

capture oneline-graph
capture oneline-graph-all --all
