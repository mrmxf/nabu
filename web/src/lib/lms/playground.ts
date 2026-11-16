// Client half of the `playground` widget. The server renders
//   <div class="lms-playground" style="--lms-pg-h:28rem | --lms-pg-ratio:16/9">
//     <iframe src="/content/…/play/index.html#theme=light" sandbox="allow-scripts" …>
//     <button class="lms-pg-full" hidden>⤢</button>
//   </div>
// (internal/content/contentwidgets.go, renderPlayground). This adds the three
// things HTML alone can't do: tell the page the current theme, let the page set
// its own height, and full screen. Nothing is mounted; there is no component.
//
// The frame is sandboxed WITHOUT allow-same-origin, so its messages arrive from
// origin "null". A message is accepted only when its source is that frame's own
// contentWindow, so one playground can't resize another and nothing else on
// the page can pose as one. Only {nabu:"play", type:"height", px} is acted on;
// `emit` and anything else is ignored until phase 2 defines it.

/** The theme the page is showing: a forced data-theme, else the OS preference. */
function currentTheme(): "light" | "dark" {
  const forced = document.documentElement.dataset.theme;
  if (forced === "light" || forced === "dark") return forced;
  return matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light";
}

/** Sets the frame's #theme= without reloading it (a fragment-only change). */
function setTheme(frame: HTMLIFrameElement, theme: string) {
  const src = frame.getAttribute("src") ?? "";
  const base = src.split("#")[0];
  const next = `${base}#theme=${theme}`;
  if (src !== next) frame.setAttribute("src", next);
}

/** Clamps a requested height to 12rem..90vh, in px. */
function clampHeight(px: number): number {
  const rem =
    parseFloat(getComputedStyle(document.documentElement).fontSize) || 16;
  const min = 12 * rem;
  const max = 0.9 * window.innerHeight;
  return Math.round(Math.min(Math.max(px, min), Math.max(min, max)));
}

type PlayMessage = { nabu: "play"; type: "height"; px: number };

function isHeightMessage(d: unknown): d is PlayMessage {
  if (!d || typeof d !== "object") return false;
  const m = d as Record<string, unknown>;
  return (
    m.nabu === "play" &&
    m.type === "height" &&
    typeof m.px === "number" &&
    Number.isFinite(m.px)
  );
}

/**
 * Wires every `.lms-playground` under root. Returns a disposer that removes the
 * listeners and observers (call before re-hydrating a new slide).
 */
export function hydratePlaygrounds(root: HTMLElement): () => void {
  const boxes = Array.from(
    root.querySelectorAll<HTMLElement>(".lms-playground"),
  );
  if (boxes.length === 0) return () => {};
  const cleanups: (() => void)[] = [];

  const frames = new Map<Window, HTMLElement>(); // contentWindow -> its box
  const pairs: { box: HTMLElement; frame: HTMLIFrameElement }[] = [];
  for (const box of boxes) {
    const frame = box.querySelector("iframe");
    if (!frame) continue;
    pairs.push({ box, frame });

    const full = box.querySelector<HTMLButtonElement>(".lms-pg-full");
    if (full && document.fullscreenEnabled) {
      full.hidden = false;
      const onClick = () => {
        if (document.fullscreenElement === box) void document.exitFullscreen();
        else void box.requestFullscreen().catch(() => {});
      };
      full.addEventListener("click", onClick);
      cleanups.push(() => full.removeEventListener("click", onClick));
    }
  }

  // Theme: now, on the toggle (data-theme on <html>) and on an OS change.
  const applyTheme = () => {
    const t = currentTheme();
    for (const { frame } of pairs) setTheme(frame, t);
  };
  applyTheme();
  const mo = new MutationObserver(applyTheme);
  mo.observe(document.documentElement, {
    attributes: true,
    attributeFilter: ["data-theme"],
  });
  const mq = matchMedia("(prefers-color-scheme: dark)");
  mq.addEventListener("change", applyTheme);
  cleanups.push(() => {
    mo.disconnect();
    mq.removeEventListener("change", applyTheme);
  });

  // Height: only from a frame's own window. contentWindow is null until the
  // frame is attached, so look it up per message rather than caching early.
  const onMessage = (e: MessageEvent) => {
    if (!isHeightMessage(e.data)) return;
    frames.clear();
    for (const { box, frame } of pairs)
      if (frame.contentWindow) frames.set(frame.contentWindow, box);
    const box = e.source ? frames.get(e.source as Window) : undefined;
    if (!box) return;
    // An authored ratio is the author's choice: it wins over the page's request.
    if (box.style.getPropertyValue("--lms-pg-ratio")) return;
    box.style.setProperty("--lms-pg-h", `${clampHeight(e.data.px)}px`);
  };
  window.addEventListener("message", onMessage);
  cleanups.push(() => window.removeEventListener("message", onMessage));

  return () => cleanups.forEach((fn) => fn());
}
