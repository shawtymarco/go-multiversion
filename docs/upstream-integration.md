# Upstream integration boundary

## Exact sources

- Core native wire: shawtymarco/gophertunnel main `6e701dd`, upstream v1.64.0 (`50defa7`,
  PR 563, 1.26.70 / protocol 2259) plus the fork transport; see `versions/1.26.70-native.md`. Before 1.26.70 the
  root module used upstream master `0e179fc4bb08` (1.26.60 / 2225) with no replacement.
- Previous transport fork: `1fa0b31e78a8e76dc261e86792aacd3c2da8ff25`.
  Its diff against the native upstream commit contains legacy negotiation and
  encryption, receive-order/spawn fixes, GameData synchronization, configurable
  MTU, skin normalization and dual-transport lifecycle changes. Switching to
  upstream does not imply these unrelated fixes were merged or are unnecessary.
- Official Dragonfly master: `106fdc28d09a` (v0.11.7-0.20261104184903), which includes the merged PR 1481
  (2026-10-28); the `dragonfly` module builds and passes its tests against it with no replacement.
- Compatible native Dragonfly PR source: df-mc/dragonfly PR 1481,
  `d86aefd9ff9b6a357d6dfadab2093af811545256`.
  This is the same stable registry source already locked in `data/v2225`.
- Native hash bridge ported from this project's existing Dragonfly integration
  (shawtymarco/dragonfly `0f954a8c0a128e2cc63f27cf048b93255d6061c6`,
  `server/native_protocol.go`), preserving its packet
  semantics while moving ownership into the optional module.

No historical packet wire layout or snapshot is changed. The existing per-version
source locks and independent byte oracles remain applicable.

## Implemented ownership change

From 1.26.70 the root module replaces gophertunnel with the shawtymarco transport fork
again, and the default catalogue includes 419/475/486 with the 419 CFB8 method. The
former `legacytransport` opt-in became the `upstreamtransport` opt-out, which keeps only
protocol 748 and newer for consumers on upstream gophertunnel.

The optional `dragonfly` module uses Config.Listeners and session.Conn rather than
fork-specific AcceptedProtocolsProvider or pre-hash encoder hooks. The actual
finalized BlockRegistry already satisfies mapping.BlockRegistry. Initial item
mapping comes from upstream GameData/ItemRegistry, avoiding a separate item-table
export and preserving custom-entry updates.

Chunk conversion is based on the exact PR's `server/world/chunk/encode.go`,
`encoding.go`, `decode.go` and `server/session/chunk.go`: version-9 sub-chunks,
numeric zigzag palette entries, little-endian packed indices, and one 3D biome
storage per dimension section. Each palette is remapped and deduplicated, indices
are repacked at the smallest valid width, and biome reuse markers retain their
previous-section meaning. The converter handles both full LevelChunk payloads
and request-mode biome packets followed by SubChunk responses. It preserves
trailing border/block-entity bytes and rejects malformed input.

The connection reports ClientCacheEnabled=false to Dragonfly before any encoding
or cache hashing. Cached LevelChunk/SubChunk or cache-miss output is rejected.
This intentionally trades cache efficiency for a self-contained integration.

Native block/item/event conversion remains direct between local runtime IDs and
full state hashes. Historical adapters still map directly to/from the local native
registry; no version chaining is introduced.

## Validation and remaining gates

The root tests and vet run against upstream gophertunnel. The optional module's
dedicated CI runner substitutes the exact PR source in a temporary modfile only.
It checks:

- palette round trips, high-bit hashes, deduplication/width changes, invalid
  indices, truncation, biome reuse and preserved NBT tails;
- the real upstream chunk encoder through every modern adapter in all three
  vanilla dimensions, with matching LevelChunk/SubChunk semantics;
- native hash packet conversions in both directions and non-mutation;
- automated Dragonfly server joins through the native and all modern wire codecs;
- explicit cache rejection and configuration validation.

The Dragonfly PR is merged and the module pins official Dragonfly master. Before publishing this module,
remove the workspace core replacement (`replace github.com/shawtymarco/go-multiversion => ..`), pin a
published core revision and rerun ordinary builds with no replacement. The root module can be released
independently.

Real Mojang clients, custom resource-pack content, sustained chunk traffic,
inventory/crafting interactions, transfers, and upstream transport race/load
behaviour remain validation gates. This change does not deploy a server or claim
that automated joins establish gameplay support. NetherNet and cache-enabled
translation are outside this first adapter.

## Wire audit of 2026-12-23

Protocols 748 to 2225 were compared with NetherGamesMC/PocketMine-MP `5ad72fa21`,
its BedrockProtocol `2690898` and BedrockData `8fd1fbc`, and with Mojang's
bedrock-protocol-docs for protocols 748 to 2169. The historical
gophertunnel commits behind the older adapters have errors of their own, so these
fields follow the game instead of the commit:

- 748: `StartUsingItem` is input flag 53; later flags are not shifted. Note
  instruments 5/6 and 7/8 are swapped before 1.21.50 (also 419/475/486).
- 748 and 766: movement mode 2 (rewind), varint inventory options, a fixed int32
  agent action, varint actor and volume IDs, and sound 533 `bundle.insert_fail`.
- 748 to 924: `ForceExperimentalGameplay` is an optional bool.
- 748 to 1001: `HurtArmour.ArmourSlots` is an unsigned varint64.
- 975 and 1001: a float command argument is type 3.
- 2225: passenger block data in AddPlayer and AddActor omits the 1.26.70 fields.

From forks of this repository (MIT): KyarottoOwO `overnight-fixes` commits are
cherry-picked with their authorship. The `HurtArmour`, inventory option and
movement mode corrections were first made in SovaMC `d259a328`, `f39dd116` and
`1392c61d`; they were checked against the sources above and reimplemented.

Known and unchanged: PlayerVideoCapture on 827 to 924 differs from the game's
layout. Nothing in Dragonfly sends it. No real client was used for this audit.
