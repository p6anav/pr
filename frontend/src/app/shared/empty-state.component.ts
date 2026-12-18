import { Component, Input } from '@angular/core';

@Component({
  selector: 'app-empty-state',
  standalone: true,
  template: `<div class="empty">{{ message }}</div>`,
})
export class EmptyStateComponent { @Input() message = 'Nothing here yet.'; }
