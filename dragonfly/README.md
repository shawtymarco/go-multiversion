# Upstream Dragonfly adapter

This is an optional integration module. The core go-multiversion module does not
import Dragonfly. This module pins upstream Dragonfly master `c57ad881c65c` (1.26.70)
and applies the same gophertunnel replacement as the core. Real-client gameplay, NetherNet and cache-enabled translation remain open (see
[release gates](../docs/upstream-integration.md)).

## Intended integration

Once this module is released:

```go
import mvdragonfly "github.com/shawtymarco/go-multiversion/dragonfly"

// uc and conf are the application's existing Dragonfly configurations.
if err := mvdragonfly.Enable(&conf, uc.Network.Address); err != nil {
    return err
}
srv := conf.New()
```

`Enable` replaces all configured listeners with one RakNet listener. It preserves
authentication, admission policy, resource packs, compression, status provider
and maximum player count. For explicit composition or a protocol floor:

```go
conf.Listeners = []func(server.Config) (server.Listener, error){
    (mvdragonfly.Config{MinimumProtocol: 827}).Listener(uc.Network.Address),
}
```

The factory runs after Dragonfly finalises the actual block registry. Item
mapping uses the real GameData/ItemRegistry, including server custom items.
Historical packet codecs run in gophertunnel; chunk payloads are translated by
the session connection wrapper before those codecs. Native connections use
full block-state hashes; historical connections use their own numeric registries.

Chunk caching is disabled at the session connection boundary for all clients.
LevelChunk, SubChunk and biome palettes are decoded, mapped, deduplicated and
repacked without changing world chunks. Border/NBT bytes and sub-chunk indices
are preserved. Unexpected cached payloads fail closed. Existing native cache
hashes are never reused after translation.

Only the catalogue's 1.21.40+ families and native 1.26.70 are enabled. This module does not
enable 419/475/486 even though the core default catalogue does. NetherNet listener setup is
not implemented here. A later upstream encoder/hash change must be audited
before advancing the Dragonfly pin; applying these conversions twice is invalid.

## Reproducible development check

Run `go test ./...` and `go vet ./...` inside this directory. CI checks it like
every other module.

The `go-multiversion => ..` replacement is repository-relative development
wiring, not a published dependency pin. Before release, pin the published core
commit, remove that replacement and rerun the module tests. Automated joins do not
replace Mojang-client checks for inventory, crafting, block rendering and gameplay.
