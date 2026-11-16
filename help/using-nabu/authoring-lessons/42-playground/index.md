---
title: A playground
params:
  readiness: production
  kind: human
---
A tiny playground made with the starter kit: three sliders mix a colour, and the
page shows its CSS. Toggle the theme or open it full screen. How it is built is
in the Playgrounds section of [Inline widgets](help:authoring-lessons#widgets).

{{< LMS t="playground" src="play/index.html" title="Colour mixer" >}}

The slide's folder:

```
42-playground/
  index.md        # this slide
  play/
    index.html    # loads /nabu-play.css, /nabu-play.js and mixer.js
    mixer.js
```
