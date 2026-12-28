# Sourced by prepare, refresh and check so that they agree on the toolchain and its caches.

# The Go toolchain comes from the development shell; never fetch another.
export GOTOOLCHAIN=local

# With TONARY_CACHE set, nothing the tools keep may land in $HOME. GOPATH holds the
# checksum database cache; the XDG directories catch Go telemetry and Vitest's token.
if [ -n "${TONARY_CACHE:-}" ]; then
  mkdir -p "$TONARY_CACHE"
  export GOPATH="$TONARY_CACHE/go"
  export GOMODCACHE="$TONARY_CACHE/go-mod"
  export GOCACHE="$TONARY_CACHE/go-build"
  export npm_config_cache="$TONARY_CACHE/npm"
  export BUF_CACHE_DIR="$TONARY_CACHE/buf"
  export XDG_CACHE_HOME="$TONARY_CACHE/xdg/cache"
  export XDG_CONFIG_HOME="$TONARY_CACHE/xdg/config"
  export XDG_DATA_HOME="$TONARY_CACHE/xdg/data"
fi
