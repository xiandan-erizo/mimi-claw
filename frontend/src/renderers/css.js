// renderers/css.js — CSS theme renderer driver

let containerEl = null;
let currentStateMap = {};
let currentClass = '';

/**
 * Initialize the CSS renderer.
 * @param {object} themeInfo - theme manifest data from backend
 */
export async function init(themeInfo) {
    containerEl = document.getElementById('pet-container');
    currentStateMap = themeInfo.stateMap || {};

    // 1. Inject theme CSS
    const link = document.getElementById('theme-style');
    if (link) {
        link.href = `/themes/${themeInfo.id}/${themeInfo.entry.css}`;
    }

    // 2. Load and inject fragment.html if provided
    if (themeInfo.entry.html) {
        try {
            const resp = await fetch(`/themes/${themeInfo.id}/${themeInfo.entry.html}`);
            if (resp.ok) {
                containerEl.innerHTML = await resp.text();
            }
        } catch (e) {
            console.warn("[css-renderer] Could not load fragment.html:", e);
        }
    }

    // 3. Set initial state
    setState('idle');

    console.log(`[css-renderer] Theme "${themeInfo.name}" loaded.`);
}

/**
 * Transition to a new visual state.
 * @param {string} stateName - one of idle/thinking/speaking/excited/error
 */
export function setState(stateName) {
    if (!containerEl) return;

    // Remove old class
    if (currentClass) {
        containerEl.classList.remove(currentClass);
    }

    // Add new class
    const newClass = currentStateMap[stateName] || currentStateMap['idle'] || '';
    if (newClass) {
        containerEl.classList.add(newClass);
    }
    currentClass = newClass;
}
