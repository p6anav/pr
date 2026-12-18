import { Component, EventEmitter, Input, Output } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { RouterLink } from '@angular/router';
import { StatusBadgeComponent } from './status-badge.component';
import { EmptyStateComponent } from './empty-state.component';
import { LoadingSkeletonComponent } from './loading-skeleton.component';

export interface Column { key: string; label: string; sortable?: boolean; type?: 'badge' | 'text' | 'link'; }

@Component({
  selector: 'app-data-table',
  standalone: true,
  imports: [CommonModule, FormsModule, RouterLink, StatusBadgeComponent, EmptyStateComponent, LoadingSkeletonComponent],
  template: `
    <div class="row" style="margin-bottom:12px">
      <input placeholder="Search…" [ngModel]="query" (ngModelChange)="onSearch($event)" style="max-width:260px" />
      <ng-content />
    </div>
    @if (loading) {
      <app-loading-skeleton [count]="5" />
    } @else if (rows.length === 0) {
      <app-empty-state [message]="emptyMessage" />
    } @else {
      <table>
        <thead>
          <tr>
            @for (col of columns; track col.key) {
              <th (click)="sort(col)" [style.cursor]="col.sortable ? 'pointer' : 'default'">
                {{ col.label }}
                @if (sortBy === col.key) { <span>{{ sortOrder === 'asc' ? '▲' : '▼' }}</span> }
              </th>
            }
            <ng-content select="[actions-header]" />
          </tr>
        </thead>
        <tbody>
          @for (r of rows; track r.id) {
            <tr>
              @for (col of columns; track col.key) {
                <td>
                  @if (col.type === 'badge') { <app-status-badge [value]="r[col.key]" /> }
                  @else if (col.type === 'link') {
                    <a [routerLink]="linkBase ? [linkBase, r[col.key]] : null">{{ r[col.key] }}</a>
                  }
                  @else { {{ r[col.key] }} }
                </td>
              }
              <ng-content select="[actions-cell]" />
            </tr>
          }
        </tbody>
      </table>
      @if (total > pageSize) {
        <div class="row" style="justify-content:space-between;margin-top:12px;font-size:13px;color:#64748B">
          <span>Showing {{ (page - 1) * pageSize + 1 }}–{{ min(page * pageSize, total) }} of {{ total }}</span>
          <div class="row">
            <button class="btn secondary" [disabled]="page === 1" (click)="goPage(page - 1)">Previous</button>
            <button class="btn secondary" [disabled]="page * pageSize >= total" (click)="goPage(page + 1)">Next</button>
          </div>
        </div>
      }
    }
  `,
})
export class DataTableComponent {
  @Input() columns: Column[] = [];
  @Input() rows: any[] = [];
  @Input() loading = false;
  @Input() total = 0;
  @Input() page = 1;
  @Input() pageSize = 20;
  @Input() query = '';
  @Input() sortBy = '';
  @Input() sortOrder: 'asc' | 'desc' = 'desc';
  @Input() emptyMessage = 'No records.';
  @Input() linkBase: string | null = null;

  @Output() queryChange = new EventEmitter<string>();
  @Output() sortChange = new EventEmitter<{ by: string; order: 'asc' | 'desc' }>();
  @Output() pageChange = new EventEmitter<number>();

  onSearch(v: string) { this.query = v; this.queryChange.emit(v); }
  sort(col: Column) {
    if (!col.sortable) return;
    const order: 'asc' | 'desc' = this.sortBy === col.key && this.sortOrder === 'asc' ? 'desc' : 'asc';
    this.sortBy = col.key;
    this.sortOrder = order;
    this.sortChange.emit({ by: col.key, order });
  }
  goPage(p: number) { this.pageChange.emit(p); }
  min(a: number, b: number) { return Math.min(a, b); }
}
