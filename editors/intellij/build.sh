#!/bin/bash
# Build the Moxie IntelliJ plugin without Gradle: compile against the IDE's own
# jars and zip the result. Gradle would download a second copy of the IDE; the
# IDE is right there, so use it.
#
#   ./build.sh [path-to-idea]
#
# Default path: /opt/idea-IC-* (the first match), override with $IDEA_HOME.
set -eu

here=$(cd "$(dirname "$0")" && pwd)
idea=${1:-${IDEA_HOME:-$(echo /opt/idea-IC-* | cut -d' ' -f1)}}

if [ ! -d "$idea/lib" ]; then
    echo "build: no IntelliJ at $idea (pass the path or set IDEA_HOME)" >&2
    exit 2
fi

javac=$(command -v javac || true)
[ -n "$javac" ] || { echo "build: javac not found" >&2; exit 2; }

out="$here/build"
rm -rf "$out"
mkdir -p "$out/classes"

cp=$(find "$idea/lib" -name '*.jar' -printf '%p:' 2>/dev/null)
cp+=$(find "$idea/plugins" -name '*.jar' -printf '%p:' 2>/dev/null)

find "$here/src" -name '*.java' > "$out/sources.txt"
"$javac" -encoding UTF-8 -source 17 -target 17 -nowarn \
    -cp "$cp" -d "$out/classes" "@$out/sources.txt"

cp -r "$here/resources/." "$out/classes/"

version=$(sed -n 's/^version=//p' "$here/plugin.properties" 2>/dev/null || true)
[ -n "${version:-}" ] || version=0.1.0

# Stamp the version into the descriptor COPY. IntelliJ reads <version> from
# META-INF/plugin.xml, not from the zip or jar name, and with no tag it shows
# 0.0.0 - which makes "which build is loaded" unanswerable from the Plugins
# list. The repository copy carries no version so it cannot go stale.
sed -i "s|<vendor>moxie</vendor>|<vendor>moxie</vendor>\n    <version>${version}</version>|" \
    "$out/classes/META-INF/plugin.xml"
grep -q "<version>${version}</version>" "$out/classes/META-INF/plugin.xml" || {
    echo "build: could not stamp the version into plugin.xml" >&2
    exit 1
}

# Name the zip by the IDE it was built against: an IDE bumps
# package-local API every release, so a jar that compiles on 242 is not
# evidence that it loads on 243.
idebuild=$(cat "$idea/build.txt" 2>/dev/null || echo unknown)
jar="$out/moxie-$version.jar"
"$(command -v jar)" cf "$jar" -C "$out/classes" .

stage="$out/stage/Moxie"
mkdir -p "$stage/lib"
cp "$jar" "$stage/lib/"

zip="$here/moxie-$version-$idebuild.zip"
rm -f "$zip"
# jar can zip a directory tree, and every JDK has it; zip(1) is not always
# installed.
(cd "$out/stage" && "$(command -v jar)" cfM "$zip" Moxie)

echo "built $zip"
echo "install: Settings > Plugins > gear > Install Plugin from Disk > $zip"
