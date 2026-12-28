#!/bin/sh
set -eu

main() {
  repo=agardenat/heynestor
  releases="https://github.com/$repo/releases"

  say() { printf '==> %s\n' "$*"; }
  die() { printf 'heynestor : %s\n' "$*" >&2; exit 1; }
  has() { command -v "$1" >/dev/null 2>&1; }
  as_root() {
    if [ "$(id -u)" -eq 0 ]; then "$@"; else sudo "$@"; fi
  }

  os=$(uname -s)
  case "$os" in
    Linux) os=linux ;;
    Darwin) os=darwin ;;
    *) die "système $os non pris en charge par ce script (Windows : install.ps1)" ;;
  esac
  case "$(uname -m)" in
    x86_64 | amd64) arch=amd64 rarch=x86_64 ;;
    aarch64 | arm64) arch=arm64 rarch=aarch64 ;;
    *) die "architecture $(uname -m) non publiée" ;;
  esac

  if has brew; then
    if brew list --versions heynestor >/dev/null 2>&1; then
      brew upgrade "$repo/heynestor"
      return
    elif [ "$os" = darwin ]; then
      brew install "$repo/heynestor"
      return
    fi
  fi

  has curl || die "curl absent"
  latest=$(curl -fsSLI -o /dev/null -w '%{url_effective}' "$releases/latest") || die "$releases injoignable"
  latest=${latest##*/v}
  case "$latest" in
    '' | *[!0-9.]*) die "dernière version introuvable" ;;
  esac
  current=
  if has heynestor; then
    current=$(heynestor version 2>/dev/null | awk '{ print $2; exit }')
  fi
  if [ "$current" = "v$latest" ]; then
    say "heynestor $latest : à jour"
    return
  fi

  kind=tar
  if [ "$os" = linux ] && { [ "$(id -u)" -eq 0 ] || has sudo; }; then
    if has apt-get && has dpkg; then
      kind=deb
    elif has rpm && { has dnf || has yum; }; then
      kind=rpm
    fi
  fi
  case "$kind" in
    deb) name="heynestor_${latest}_$arch.deb" ;;
    rpm) name="heynestor-$latest-1.$rarch.rpm" ;;
    tar) name="heynestor_${latest}_${os}_$arch.tar.gz" ;;
  esac

  tmp=$(mktemp -d)
  chmod 755 "$tmp"
  trap 'rm -f "$tmp/$name" "$tmp/SHA256SUMS" "$tmp/heynestor"; rmdir "$tmp"' EXIT
  say "téléchargement de $name"
  curl -fsSL -o "$tmp/$name" "$releases/download/v$latest/$name" || die "téléchargement de $name impossible"
  curl -fsSL -o "$tmp/SHA256SUMS" "$releases/download/v$latest/SHA256SUMS" || die "téléchargement de SHA256SUMS impossible"
  want=$(awk -v f="$name" '$2 == f { print $1 }' "$tmp/SHA256SUMS")
  if has sha256sum; then
    got=$(sha256sum "$tmp/$name" | awk '{ print $1 }')
  else
    got=$(shasum -a 256 "$tmp/$name" | awk '{ print $1 }')
  fi
  [ -n "$want" ] && [ "$want" = "$got" ] || die "empreinte de $name incorrecte"

  case "$kind" in
    deb)
      chmod 644 "$tmp/$name"
      if ! as_root apt-get install -y -q "$tmp/$name" </dev/null; then
        say "nouvel essai après mise à jour de la liste des paquets"
        as_root apt-get update -q </dev/null || true
        as_root apt-get install -y -q "$tmp/$name" </dev/null ||
          as_root apt-get install -y -q --no-install-recommends "$tmp/$name" </dev/null
      fi
      bin=/usr/bin
      ;;
    rpm)
      if has dnf; then as_root dnf install -y -q "$tmp/$name" </dev/null; else as_root yum install -y -q "$tmp/$name" </dev/null; fi
      bin=/usr/bin
      ;;
    tar)
      bin=${HEYNESTOR_BIN:-$HOME/.local/bin}
      tar -xzf "$tmp/$name" -C "$tmp" heynestor
      mkdir -p "$bin"
      install -m 755 "$tmp/heynestor" "$bin/heynestor"
      ;;
  esac
  say "$("$bin/heynestor" version) : $bin/heynestor"
  case ":$PATH:" in
    *":$bin:"*) ;;
    *) say "ajouter $bin au PATH" ;;
  esac
}

main "$@"
