import { Component, signal, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { ApiService } from '../../core/api/api.service';
import { ToastService } from '../../core/toast.service';

interface Notif { id: number; type: string; message: string; is_read: boolean; created_at: string; }

@Component({
  selector: 'app-notifications',
  standalone: true,
  imports: [CommonModule],
  template: `
    <div class="topbar"><h2>Notifications</h2></div>
    @if (loading()) { <div class="empty">Loading…</div> }
    @else if (items().length === 0) { <div class="empty">No notifications.</div> }
    @else {
      <div class="card">
        @for (n of items(); track n.id) {
          <div style="padding:10px 0;border-bottom:1px solid #E2E8F0;display:flex;justify-content:space-between;align-items:center">
            <div>
              <div [style.font-weight]="n.is_read ? 400 : 600">{{ n.message }}</div>
              <div style="font-size:12px;color:#64748B">{{ n.type }} • {{ n.created_at }}</div>
            </div>
            @if (!n.is_read) { <button class="btn secondary" (click)="markRead(n)">Mark read</button> }
          </div>
        }
      </div>
    }
  `,
})
export class NotificationsComponent implements OnInit {
  items = signal<Notif[]>([]);
  loading = signal(true);
  constructor(private api: ApiService, private toast: ToastService) {}
  ngOnInit() { this.load(); }
  load() {
    this.loading.set(true);
    this.api.get<{ items: Notif[] }>('/notifications').subscribe({
      next: r => { this.items.set(r.items); this.loading.set(false); },
      error: () => this.loading.set(false),
    });
  }
  markRead(n: Notif) {
    this.api.patch(`/notifications/${n.id}/read`, {}).subscribe(() => { this.toast.show('Marked read'); this.load(); });
  }
}
