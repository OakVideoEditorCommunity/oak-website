# Proxies, cache and playback

Play the source, then the same passage in the sequence. If both stutter, check decoding and storage first. If only the layered section struggles, try a sequence cache.

| Feature | What it stores | Best for |
|---|---|---|
| Proxy | A playback copy of source media | Repeated use of demanding footage |
| Sequence cache | Rendered results for a timeline range | Composites and complex effects |
| Export | Standalone deliverable | External review and publication |

## Generate a video proxy

1. Select video in **Project** and locate its proxy generation control. Wait for another running encode to finish or cancel it first.
2. Once ready, check that the proxy is enabled for this source and **Tools → Use Proxy Media** is checked. The global switch alone does not generate files.
3. Toggle between proxy and original at the same time and compare playback. Return to the original for focus, noise and small text checks.

**Toggle ready proxies on footage** switches existing proxies. If the result seems reversed, inspect whether the individual source button offers to enable or disable its proxy.

## Cache just the difficult section

1. Mark the problem area in the sequence with **I** and **O**. Leave some time on both sides of transitions.
2. Choose **Sequence → Cache in/out**. Review the requested disk space and confirm. Use **Cache sequence** if you need the entire timeline.
3. Press **Shift+Space** to replay the range when ready. Recheck the passage after changing effects or timing.
4. Use **Sequence → Clear sequence cache** to reclaim space. Keep source media and project libraries separate from regenerable cache files.

## If playback still drops frames

Bypass one effect at a time and replay the same passage. If a plug-in is involved, see [safe startup](./trouble.md#startup). [Export a short range](./export.md) to distinguish preview performance from missing frames in the media.
