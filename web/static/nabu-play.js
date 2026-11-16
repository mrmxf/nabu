/* nabu-play.js — the playground starter kit (script half). No dependencies, no CDN.
 *
 * Load it from your playground page as a CLASSIC script (not type="module": the
 * playground runs on an opaque origin, and module scripts need CORS):
 *
 *   <link rel="stylesheet" href="/nabu-play.css">
 *   <script src="/nabu-play.js"></script>
 *
 * It does three things for you:
 *   1. Theme: reads #theme=light|dark from the page address (Nabu sets it and
 *      changes it when the student toggles the theme) and sets data-theme on
 *      <html>, which nabu-play.css styles. nabuPlay.onTheme(fn) tells you too.
 *   2. Height: tells the slide how tall your page is, on load and whenever it
 *      changes, so the frame fits without a scroll bar. Avoid heights in vh or
 *      100% on html/body: they follow the frame and the frame follows them.
 *   3. nabuPlay.emit(key, value): sends a named value to the slide. Nabu ignores
 *      it for now; a later version will save it with the student's work.
 *
 * Messages to the slide have the shape {nabu:"play", type, ...}. Outside Nabu
 * (the page opened on its own) nothing is sent and everything else still works.
 */
(function () {
	'use strict';
	var root = document.documentElement;
	var framed = window.parent !== window;
	var themeFns = [];

	function send(msg) {
		if (framed) window.parent.postMessage(msg, '*');
	}

	// ── 1. theme ────────────────────────────────────────────────────────────────
	function readTheme() {
		var m = /(?:^#|&)theme=(light|dark)(?:&|$)/.exec(location.hash);
		if (m) return m[1];
		return window.matchMedia && matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
	}
	function applyTheme() {
		var t = readTheme();
		if (root.getAttribute('data-theme') === t) return;
		root.setAttribute('data-theme', t);
		for (var i = 0; i < themeFns.length; i++) {
			try {
				themeFns[i](t);
			} catch (e) {
				console.error(e);
			}
		}
	}
	applyTheme();
	window.addEventListener('hashchange', applyTheme);

	// ── 2. height ───────────────────────────────────────────────────────────────
	// Measure the content (body's bottom edge plus its margin), not the document:
	// a document is never shorter than its frame, so it could only ever grow.
	var lastPx = -1;
	var queued = false;
	function measure() {
		var b = document.body;
		if (!b) return 0;
		var mb = parseFloat(getComputedStyle(b).marginBottom) || 0;
		return Math.ceil(b.getBoundingClientRect().bottom + window.scrollY + mb);
	}
	function postHeight() {
		queued = false;
		var px = measure();
		if (px > 0 && px !== lastPx) {
			lastPx = px;
			send({ nabu: 'play', type: 'height', px: px });
		}
	}
	// setTimeout, not requestAnimationFrame: browsers pause rAF in an off-screen
	// cross-origin frame, so a playground below the fold would keep its default
	// height until scrolled to, then jump.
	function queueHeight() {
		if (queued) return;
		queued = true;
		setTimeout(postHeight, 16);
	}
	function startHeight() {
		queueHeight();
		if (window.ResizeObserver) new ResizeObserver(queueHeight).observe(document.body);
		window.addEventListener('load', queueHeight); // images and fonts settle late
	}
	if (document.body) startHeight();
	else document.addEventListener('DOMContentLoaded', startHeight);

	// ── 3. the public API ───────────────────────────────────────────────────────
	window.nabuPlay = {
		/** The current theme, "light" or "dark". */
		theme: function () {
			return root.getAttribute('data-theme') || readTheme();
		},
		/** Calls fn("light"|"dark") whenever the theme changes (e.g. to redraw a canvas). */
		onTheme: function (fn) {
			if (typeof fn === 'function') themeFns.push(fn);
		},
		/** Re-sends the height now, e.g. after you change the page without resizing body. */
		resize: function () {
			lastPx = -1;
			queueHeight();
		},
		/** Sends a named value to the slide (key: a short name; value: text, number, true/false, or a small object). */
		emit: function (key, value) {
			if (typeof key !== 'string' || key === '') throw new TypeError('nabuPlay.emit: key must be a non-empty string');
			send({ nabu: 'play', type: 'emit', key: key, value: value });
		}
	};
})();
