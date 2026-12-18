// Keeps a departure after its arrival, and the price in step with what is
// chosen. The server works the price out; without this script its button
// does the same.
const day = 86400000;
for (const form of document.querySelectorAll('[data-dates]')) {
    const { arrival, departure } = form.elements;
    const between = () => Math.round((departure.valueAsNumber - arrival.valueAsNumber) / day);
    let nights = Math.max(1, between() || 1);
    arrival.addEventListener('change', () => {
        if (!arrival.valueAsDate) return;
        departure.min = new Date(arrival.valueAsNumber + day).toISOString().slice(0, 10);
        if (!(between() >= 1)) departure.valueAsNumber = arrival.valueAsNumber + nights * day;
    });
    departure.addEventListener('change', () => { if (between() >= 1) nights = between(); });
}

// On a room's page each change asks for the page anew and takes the parts
// that depend on it. Only the newest answer counts.
const live = document.querySelector('[data-live]');
if (live) {
    const box = live.closest('.booking');
    let asked = 0;
    let timer;
    const refresh = async () => {
        if (!live.checkValidity()) return;
        const mine = ++asked;
        const url = `${location.pathname}?${new URLSearchParams(new FormData(live))}`;
        box.setAttribute('aria-busy', 'true');
        try {
            const answer = await fetch(url, { headers: { Accept: 'text/html' } });
            if (!answer.ok) throw new Error(answer.status);
            const page = new DOMParser().parseFromString(await answer.text(), 'text/html');
            if (mine !== asked) return;
            const focused = document.activeElement?.name === 'plan' && document.activeElement.value;
            for (const part of box.querySelectorAll('[data-swap]')) {
                part.replaceChildren(...page.querySelector(`[data-swap="${part.dataset.swap}"]`).childNodes);
            }
            if (focused) live.querySelector(`[name=plan][value="${focused}"]`)?.focus();
            history.replaceState(null, '', url);
        } catch {
            if (mine === asked) live.submit(); // let the browser load it, or say why it cannot
        } finally {
            if (mine === asked) box.removeAttribute('aria-busy');
        }
    };
    live.addEventListener('change', refresh);
    live.addEventListener('input', (e) => {
        if (e.target.name !== 'code') return;
        clearTimeout(timer);
        timer = setTimeout(refresh, 500);
    });
    live.addEventListener('submit', (e) => { e.preventDefault(); refresh(); });
}
