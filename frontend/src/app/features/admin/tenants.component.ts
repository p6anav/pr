import { Component, signal, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { ReactiveFormsModule, FormBuilder, Validators } from '@angular/forms';
import { ApiService } from '../../core/api/api.service';
import { DataTableComponent, Column } from '../../shared/data-table.component';
import { ToastService } from '../../core/toast.service';

interface Tenant { id: number; name: string; slug: string; contact_email: string; status: string; }

@Component({
  selector: 'app-tenants',
  standalone: true,
  imports: [CommonModule, ReactiveFormsModule, DataTableComponent],
  template: `
    <div class="topbar">
      <h2>Tenants</h2>
      <button class="btn" (click)="showCreate.set(!showCreate())">+ New Tenant</button>
    </div>
    @if (showCreate()) {
      <div class="card" style="margin-bottom:16px;max-width:600px">
        <h3 style="margin-top:0">Register Tenant</h3>
        <form [formGroup]="form" (ngSubmit)="create()">
          <label>Name</label><input formControlName="name" />
          <label>Slug</label><input formControlName="slug" />
          <label>Contact Email</label><input formControlName="contact_email" type="email" />
          <label>Initial Org Admin Email</label><input formControlName="admin_email" type="email" />
          <label>Initial Org Admin Name</label><input formControlName="admin_name" />
          <label>Initial Org Admin Password</label><input formControlName="admin_password" type="password" />
          <div class="row" style="margin-top:16px">
            <button class="btn" [disabled]="form.invalid">Create</button>
            <button class="btn secondary" type="button" (click)="showCreate.set(false)">Cancel</button>
          </div>
        </form>
      </div>
    }
    <app-data-table
      [columns]="cols"
      [rows]="page().items"
      [loading]="loading()"
      [total]="page().total"
      [page]="page().page"
      [pageSize]="page().page_size"
      [query]="q()"
      emptyMessage="No tenants yet."
      (queryChange)="onSearch($event)"
      (pageChange)="onPage($event)"
    >
      <ng-container actions-header>
        <th style="width:140px"></th>
      </ng-container>
      <ng-container actions-cell>
        @for (t of page().items; track t.id) {
          <td></td>
        }
      </ng-container>
    </app-data-table>
    @if (page().items.length > 0) {
      <div class="card" style="margin-top:16px">
        <h3 style="margin-top:0">Quick Actions</h3>
        <table>
          <thead><tr><th>Tenant</th><th>Status</th><th></th></tr></thead>
          <tbody>
            @for (t of page().items; track t.id) {
              <tr>
                <td>{{ t.name }} <span style="color:#64748B;font-size:12px">({{ t.slug }})</span></td>
                <td><span class="badge" [ngClass]="t.status">{{ t.status }}</span></td>
                <td>
                  <button class="btn secondary" (click)="toggle(t)">
                    {{ t.status === 'active' ? 'Deactivate' : 'Activate' }}
                  </button>
                </td>
              </tr>
            }
          </tbody>
        </table>
      </div>
    }
  `,
})
export class TenantsComponent implements OnInit {
  cols: Column[] = [
    { key: 'name', label: 'Name', sortable: true },
    { key: 'slug', label: 'Slug' },
    { key: 'contact_email', label: 'Contact' },
    { key: 'status', label: 'Status', type: 'badge' },
  ];
  page = signal({ items: [] as Tenant[], total: 0, page: 1, page_size: 20 });
  loading = signal(true);
  showCreate = signal(false);
  q = signal('');
  form = this.fb.group({
    name: ['', Validators.required],
    slug: ['', Validators.required],
    contact_email: ['', [Validators.required, Validators.email]],
    admin_email: ['', [Validators.required, Validators.email]],
    admin_name: ['', Validators.required],
    admin_password: ['', [Validators.required, Validators.minLength(8)]],
  });

  constructor(private fb: FormBuilder, private api: ApiService, private toast: ToastService) {}
  ngOnInit() { this.load(); }

  load() {
    this.loading.set(true);
    this.api.list<Tenant>('/admin/tenants', { q: this.q(), page: this.page().page, page_size: this.page().page_size }).subscribe({
      next: p => { this.page.set(p); this.loading.set(false); },
      error: () => this.loading.set(false),
    });
  }
  onSearch(v: string) { this.q.set(v); this.page.update(p => ({ ...p, page: 1 })); this.load(); }
  onPage(p: number) { this.page.update(x => ({ ...x, page: p })); this.load(); }
  create() {
    this.api.post('/admin/tenants', this.form.value).subscribe({
      next: () => {
        this.toast.show('Tenant created');
        this.form.reset();
        this.showCreate.set(false);
        this.load();
      },
    });
  }
  toggle(t: Tenant) {
    this.api.patch(`/admin/tenants/${t.id}/status`, { status: t.status === 'active' ? 'inactive' : 'active' }).subscribe({
      next: () => { this.toast.show('Status updated'); this.load(); },
    });
  }
}
