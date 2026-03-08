// bubble.js — Speech bubble UI controller

let bubbleEl = null;
let timer = null;

export function init() {
    bubbleEl = document.getElementById('speech-bubble');
}

/**
 * Show an HTML message in the speech bubble.
 * @param {string} html - message content (supports HTML)
 * @param {number} durationMs - how long to show (0 = indefinite)
 */
export function show(html, durationMs = 4000) {
    if (!bubbleEl) return;
    bubbleEl.innerHTML = html;
    bubbleEl.classList.add('show');

    if (timer) clearTimeout(timer);
    if (durationMs > 0) {
        timer = setTimeout(() => hide(), durationMs);
    }
}

/** Show animated thinking dots. */
export function showThinking() {
    show(
        '<span class="thinking-dots"><span></span><span></span><span></span></span>',
        0 // indefinite until reply arrives
    );
}

/** Hide the bubble. */
export function hide() {
    if (!bubbleEl) return;
    bubbleEl.classList.remove('show');
    if (timer) {
        clearTimeout(timer);
        timer = null;
    }
}
