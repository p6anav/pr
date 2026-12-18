import { Component, Input } from '@angular/core';
import { CommonModule } from '@angular/common';

@Component({
  selector: 'app-loading-skeleton',
  standalone: true,
  imports: [CommonModule],
  template: `
    <div style="display:flex;flex-direction:column;gap:8px">
      @for (i of rows; track i) { <div class="skeleton"></div> }
    </div>
  `,
})
export class LoadingSkeletonComponent {
  @Input() count = 4;
  get rows() { return Array.from({ length: this.count }, (_, i) => i); }
}
