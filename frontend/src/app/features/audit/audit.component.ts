import { Component, signal, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { ApiService } from '../../core/api/api.service';
import { DataTableComponent, Column } from '../../shared/data-table.component';

@Component({
  selector: 'app-audit',
  standalone: true,
  imports: [CommonModule, DataTableComponent],
  template: `
    <div class="topbar"><h2>Audit Logs</h2></div>
    <app-data-table
      [columns]="cols"
      [rows]="page().items"
      [loading]="loading()"
      [total]="page().total"
      [page]="page().page"
      [pageSize]="page().page_size"
      emptyMessage="No audit entries yet."
      (pageChange)="onPage($event)"
    />
  `,
})
export class AuditComponent implements OnInit {
  cols: Column[] = [
    { key: 'action', label: 'Action' },
    { key: 'entity', label: 'Entity' },
    { key: 'entity_id', label: 'Entity ID' },
    { key: 'actor_id', label: 'Actor' },
    { key: 'created_at', label: 'Timestamp' },
  ];
  page = signal({ items: [] as any[], total: 0, page: 1, page_size: 20 });
  loading = signal(true);
  constructor(private api: ApiService) {}
  ngOnInit() { this.load(); }
  load() {
    this.loading.set(true);
    this.api.list<any>('/audit-logs', { page: this.page().page, page_size: this.page().page_size }).subscribe({
      next: p => { this.page.set(p); this.loading.set(false); },
      error: () => this.loading.set(false),
    });
  }
  onPage(p: number) { this.page.update(x => ({ ...x, page: p })); this.load(); }
}
