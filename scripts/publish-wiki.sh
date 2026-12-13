#!/usr/bin/env bash

ROOT="$(git rev-parse --show-toplevel)"
WIKI="${QOAK_WIKI_DIR:-$HOME/QuantumOakWiki}"

publish_wiki() {
    git -C "$WIKI" rev-parse --is-inside-work-tree \
        >/dev/null 2>&1 || {
        echo "Wiki repository unavailable: $WIKI"
        return 1
    }

    if [ -n "$(git -C "$WIKI" status --porcelain)" ]; then
        echo "Wiki has uncommitted changes. Review them first."
        return 1
    fi

    git -C "$WIKI" pull --ff-only || return 1

    cp -r "$ROOT/docs/wiki/." "$WIKI/" || return 1

    git -C "$WIKI" add . || return 1
    git -C "$WIKI" diff --cached --check || return 1

    if git -C "$WIKI" diff --cached --quiet; then
        echo "Wiki already synchronized locally."
        git -C "$WIKI" push origin HEAD
        return
    fi

    git -C "$WIKI" diff --cached --stat

    git -C "$WIKI" commit \
        -m "Synchronize QuantumOak engineering documentation" \
        && git -C "$WIKI" push origin HEAD
}

publish_wiki
