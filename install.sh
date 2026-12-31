#!/bin/sh
set -eu

say() { printf '%s\n' "$*"; }
fail() {
  printf '%s\n' "$*" >&2
  exit 1
}
ok() { printf '  ✓ %s\n' "$1"; }
need() {
  printf '  ✗ %s — %s\n' "$1" "$2"
  missing=1
}

owns_launcher() {
  grep -qxF "Exec=$bin_dir/dotnote" "$1" ||
    grep -qxF "Exec=$bin_dir/dotnote %u" "$1" ||
    grep -qxF "Exec=$desktop_exe %u" "$1"
}

launcher_entry() {
  printf '%s\n' '[Desktop Entry]' 'Type=Application' "Name=$1" 'Comment=Markdown notes' "Exec=$2"
  [ "$2" = "$bin_dir/dotnote" ] || printf '%s\n' 'MimeType=x-scheme-handler/dotnote;'
  printf '%s\n' "Icon=$3" 'Terminal=false' 'Categories=Utility;TextEditor;' 'StartupWMClass=dotnote'
}

remove_default_launcher() {
  old_dir="$HOME/.local/share"
  old_entry="$old_dir/applications/$1.desktop"
  old_icon="$old_dir/icons/hicolor/512x512/apps/$1.png"
  [ -f "$old_entry" ] && [ ! -L "$old_entry" ] || return 0
  [ "$old_entry" -ef "$apps_dir/$1.desktop" ] && return 0
  if launcher_entry "$2" "$bin_dir/dotnote" "$old_icon" | cmp -s - "$old_entry" ||
    launcher_entry "$2" "$desktop_exe %u" "$old_icon" | cmp -s - "$old_entry"; then
    rm -f "$old_entry"
    say "Removed the previous launcher: $old_entry"
  elif owns_launcher "$old_entry"; then
    say "Kept a modified Dotnote launcher: $old_entry. Remove it if you no longer need it."
  fi
}

install_app() {
  bin_dir="${HOME:?HOME is not set}/.local/bin"
  data_dir="${XDG_DATA_HOME:-${HOME}/.local/share}"
  icon_dir="$data_dir/icons/hicolor/512x512/apps"
  apps_dir="$data_dir/applications"
  mkdir -p "$bin_dir" "$icon_dir" "$apps_dir"
  desktop_exe="$(printf '%s' "$bin_dir/dotnote" | sed 's/%/%%/g')"
  case "$desktop_exe" in
    *[[:space:]\"\'\\\>\<\~\|\&\;\$\*\?\#\(\)\`]*)
      desktop_exe="\"$(printf '%s' "$desktop_exe" | sed 's/[\\"`$]/\\&/g;s/\\/\\\\/g')\""
      ;;
  esac

  launcher=dotnote
  if [ -f "$apps_dir/dotnote.desktop" ] && ! owns_launcher "$apps_dir/dotnote.desktop"; then
    launcher=dotnote-wails
    say 'Existing dotnote.desktop detected; preserving it and installing dotnote-wails.desktop.'
  fi
  if [ -f "$apps_dir/$launcher.desktop" ] && ! owns_launcher "$apps_dir/$launcher.desktop"; then
    fail 'Existing launcher belongs to another application. Nothing was installed.'
  fi
  install -m 0755 "$1" "$bin_dir/dotnote.new"
  mv -f "$bin_dir/dotnote.new" "$bin_dir/dotnote"
  if [ "$launcher" = dotnote ] && [ -f "$apps_dir/dotnote-wails.desktop" ] && owns_launcher "$apps_dir/dotnote-wails.desktop"; then
    rm -f "$apps_dir/dotnote-wails.desktop"
  fi
  name=Dotnote
  [ "$launcher" = dotnote ] || name="Dotnote (Wails)"
  install -m 0644 "$2" "$icon_dir/$launcher.png"
  launcher_entry "$name" "$desktop_exe %u" "$icon_dir/$launcher.png" >"$apps_dir/$launcher.desktop"
  chmod 0644 "$apps_dir/$launcher.desktop"
  remove_default_launcher dotnote Dotnote
  remove_default_launcher dotnote-wails 'Dotnote (Wails)'
  if command -v update-desktop-database >/dev/null 2>&1; then
    update-desktop-database "$apps_dir" || say 'Could not refresh the desktop application database.'
  fi
  say "Installed: $bin_dir/dotnote"
  say "Launcher: $apps_dir/$launcher.desktop"
  case ":$PATH:" in
    *":$bin_dir:"*) ;;
    *) say "Note: add $bin_dir to PATH to run dotnote from a terminal." ;;
  esac
}

install_from_source() {
  cd "$1"
  PATH="${PATH}:$(go env GOPATH 2>/dev/null || printf '%s' "$HOME/go")/bin"
  export PATH
  shift
  missing=0

  for tool in go node npm wails pkg-config; do
    if command -v "$tool" >/dev/null 2>&1; then ok "$tool"; else need "$tool" "install it and ensure it is on PATH"; fi
  done
  if command -v pkg-config >/dev/null 2>&1; then
    for package in gtk+-3.0 webkit2gtk-4.1; do
      if pkg-config --exists "$package"; then ok "$package"; else need "$package" "install the GTK 3 / WebKitGTK 4.1 development package"; fi
    done
  fi
  if [ "$missing" -ne 0 ]; then
    fail 'Install the missing build dependencies, then rerun ./install.sh.'
  fi

  if [ "${1:-}" = "--check" ]; then exit 0; fi
  if [ "$#" -gt 0 ]; then
    printf 'Usage: ./install.sh [--check | --release]\n' >&2
    exit 2
  fi

  wails build -tags webkit2_41
  binary="build/bin/dotnote"
  [ -x "$binary" ] || fail "Build did not produce executable: $binary"
  install_app "$binary" build/appicon.png
}

library_command() {
  distribution=""
  if [ -r /etc/os-release ]; then
    distribution="$(sed -n 's/^ID=//p;s/^ID_LIKE=//p' /etc/os-release | tr -d "\"'" | tr '\n' ' ')"
  fi
  case " $distribution " in
    *" debian "* | *" ubuntu "*) say 'sudo apt install libgtk-3-0 libwebkit2gtk-4.1-0' ;;
    *" arch "*) say 'sudo pacman -S --needed gtk3 webkit2gtk-4.1' ;;
    *" fedora "* | *" rhel "*) say 'sudo dnf install gtk3 webkit2gtk4.1' ;;
    *suse*) say 'sudo zypper install libgtk-3-0 libwebkit2gtk-4_1-0' ;;
    *) say 'Install GTK 3 and WebKitGTK 4.1 with your package manager.' ;;
  esac
}

download() {
  curl -fsSL --retry 2 -o "$2" "$1" || fail "Download failed: $1. Nothing was changed."
}

install_from_release() {
  [ "$#" -eq 0 ] || {
    printf 'Usage: install.sh [--release]\n' >&2
    exit 2
  }
  system="$(uname -s)"
  [ "$system" = Linux ] || fail "This installer is for Linux; this system is $system. Nothing was installed."
  machine="$(uname -m)"
  case "$machine" in
    x86_64 | amd64) ;;
    *) fail "Dotnote releases are built for x86-64 only; this machine is $machine. Nothing was installed." ;;
  esac
  for tool in curl tar sha256sum awk; do
    command -v "$tool" >/dev/null 2>&1 || fail "Required command \"$tool\" is not installed. Nothing was installed."
  done

  releases="${DOTNOTE_RELEASES_URL:-https://github.com/tapiaw38/dotnote/releases}"
  version="${DOTNOTE_VERSION:-}"
  if [ -n "$version" ]; then
    source_url="$releases/download/v${version#v}"
  else
    source_url="$releases/latest/download"
  fi
  archive=dotnote-linux-amd64.tar.gz

  temp_dir="$(mktemp -d)"
  trap 'rm -rf "$temp_dir"' EXIT
  trap 'exit 1' HUP INT TERM

  say "Downloading Dotnote ${version:-(latest release)}..."
  download "$source_url/SHA256SUMS" "$temp_dir/SHA256SUMS"
  download "$source_url/$archive" "$temp_dir/$archive"

  expected="$(awk -v name="$archive" '$2 == name || $2 == "*" name { print $1 }' "$temp_dir/SHA256SUMS")"
  [ -n "$expected" ] || fail "SHA256SUMS has no entry for $archive. Nothing was changed."
  actual="$(sha256sum "$temp_dir/$archive" | awk '{ print $1 }')"
  [ "$actual" = "$expected" ] || fail "Checksum mismatch for $archive. Nothing was changed."

  tar -xzf "$temp_dir/$archive" -C "$temp_dir" || fail "Could not extract $archive. Nothing was changed."
  if [ ! -f "$temp_dir/dotnote" ] || [ ! -f "$temp_dir/dotnote.png" ]; then
    fail "$archive is incomplete. Nothing was changed."
  fi

  linkage=""
  if command -v ldd >/dev/null 2>&1; then
    linkage="$(ldd "$temp_dir/dotnote" 2>&1 || true)"
  fi
  case "$linkage" in
    *"GLIBC_"*"not found"*) fail 'This system is too old: Dotnote needs glibc 2.35 or newer. Nothing was changed.' ;;
  esac

  install_app "$temp_dir/dotnote" "$temp_dir/dotnote.png"

  case "$linkage" in
    *"not found"*)
      say ''
      say 'Dotnote needs GTK 3 and WebKitGTK 4.1 to start. Install them with:'
      say "  $(library_command)"
      ;;
  esac
}

main() {
  if [ "${1:-}" = "--release" ]; then
    shift
    install_from_release "$@"
    return
  fi
  case "$0" in
    install.sh | */install.sh)
      checkout="$(dirname -- "$0")"
      if [ -f "$0" ] && [ -f "$checkout/wails.json" ]; then
        install_from_source "$checkout" "$@"
        return
      fi
      ;;
  esac
  install_from_release "$@"
}

main "$@"
