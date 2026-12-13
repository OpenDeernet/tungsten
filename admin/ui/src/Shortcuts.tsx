// Keyboard shortcuts and the "?" window that lists them.

import { X } from 'lucide-react';
import { useEffect, useRef } from 'react';

import { t } from './i18n';

const mod = navigator.platform.startsWith('Mac') ? '⌘' : 'Ctrl';

// ShortcutsDialog uses the native <dialog>, as ConfirmDialog does: focus
// moves into it, stays there, and returns where it was when it closes.
export function ShortcutsDialog({ open, onClose }: { open: boolean; onClose: () => void }) {
    const ref = useRef<HTMLDialogElement>(null);
    useEffect(() => {
        if (open) ref.current?.showModal();
        else ref.current?.close();
    }, [open]);

    const rows: [string[], string][] = [
        [[mod, 'K'], t.shortcutSearch],
        [['/'], t.shortcutSearch],
        [['G', 'D'], t.shortcutDashboard],
        [['N'], t.shortcutNew],
        [['?'], t.shortcutHelp],
        [['Esc'], t.shortcutClose],
    ];
    return (
        <dialog
            ref={ref}
            aria-labelledby="shortcuts-title"
            onCancel={(e) => {
                e.preventDefault();
                onClose();
            }}
            // A click on the backdrop lands on the dialog itself.
            onMouseDown={(e) => e.target === e.currentTarget && onClose()}
            className="m-auto w-[min(24rem,calc(100%-2rem))] rounded-xl border border-line bg-surface p-0 text-ink shadow-pop animate-pop"
        >
            <header className="flex items-center justify-between border-b border-line px-5 py-3.5">
                <h2 id="shortcuts-title" className="text-[15px] font-semibold">{t.shortcuts}</h2>
                <button type="button" onClick={onClose} aria-label={t.cancel} className="grid size-7 place-items-center rounded-md text-ink-faint hover:bg-surface-sunken hover:text-ink">
                    <X className="size-4" />
                </button>
            </header>
            <dl className="divide-y divide-line px-5 py-1">
                {rows.map(([keys, label], i) => (
                    <div key={i} className="flex items-center justify-between gap-4 py-2.5 text-sm">
                        <dt className="text-ink-muted">{label}</dt>
                        <dd className="flex gap-1">
                            {keys.map((k) => <kbd key={k} className="min-w-6 rounded border border-line-strong bg-surface-sunken px-1.5 py-0.5 text-center text-xs font-medium">{k}</kbd>)}
                        </dd>
                    </div>
                ))}
            </dl>
        </dialog>
    );
}

// useShortcuts wires the single-key shortcuts; they never fire while the
// user types in a field or holds a modifier.
export function useShortcuts(handlers: { help: () => void; dashboard: () => void; create?: () => void }) {
    useEffect(() => {
        let pendingG = 0;
        const onKey = (e: KeyboardEvent) => {
            const el = e.target as HTMLElement;
            if (e.metaKey || e.ctrlKey || e.altKey || el.isContentEditable || ['INPUT', 'TEXTAREA', 'SELECT'].includes(el.tagName)) return;
            if (document.querySelector('dialog[open], [role="dialog"]')) return;
            const k = e.key.toLowerCase();
            if (e.key === '?') {
                e.preventDefault();
                handlers.help();
            } else if (k === 'g') {
                pendingG = Date.now();
            } else if (k === 'd' && Date.now() - pendingG < 1000) {
                pendingG = 0;
                handlers.dashboard();
            } else if (k === 'n' && handlers.create) {
                e.preventDefault();
                handlers.create();
            }
        };
        window.addEventListener('keydown', onKey);
        return () => window.removeEventListener('keydown', onKey);
    }, [handlers]);
}
