import { Injectable, signal } from '@angular/core';

export interface Toast { id: number; text: string; kind: 'info' | 'error'; }

@Injectable({ providedIn: 'root' })
export class ToastService {
  items = signal<Toast[]>([]);
  show(text: string, kind: 'info' | 'error' = 'info') {
    const id = Date.now() + Math.random();
    this.items.update(a => [...a, { id, text, kind }]);
    setTimeout(() => this.items.update(a => a.filter(t => t.id !== id)), 3500);
  }
}
