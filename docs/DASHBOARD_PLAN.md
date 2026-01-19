# Dockup Dashboard Enhancement Plan

Inspired by Portainer's UX, this plan outlines a feature-rich dashboard for the Dockup Docker Auto-Update System.

---

## 🎯 Design Philosophy

- **Update-Centric**: Unlike Portainer (general container management), Dockup focuses on automated updates
- **Actionable Insights**: Every screen should help users make decisions about updates
- **Visual Clarity**: Clear status indicators, progress tracking, and health visualization
- **Minimal Clicks**: Common actions accessible within 1-2 clicks

---

## 📐 Dashboard Architecture

### Navigation Structure

```
┌─────────────────────────────────────────────────────────────┐
│  🐳 Dockup                              [🔔] [⚙️] [👤]      │
├────────────┬────────────────────────────────────────────────┤
│            │                                                │
│  Dashboard │   [Main Content Area]                          │
│  Containers│                                                │
│  Images    │                                                │
│  Updates   │                                                │
│  Schedules │                                                │
│  Webhooks  │                                                │
│  Registries│                                                │
│  Logs      │                                                │
│  Settings  │                                                │
│            │                                                │
└────────────┴────────────────────────────────────────────────┘
```

---

## 📊 Phase 1: Enhanced Dashboard Home

### 1.1 System Overview Cards
- **Total Containers** - Monitored vs unmonitored
- **Updates Available** - Urgent (security), Normal, Skipped
- **Update Health** - Success rate (24h, 7d, 30d)
- **Queue Status** - Pending, In Progress, Waiting for Window

### 1.2 Live Activity Feed
```
┌─────────────────────────────────────────────────────────────┐
│ 📡 Live Activity                                    [Pause] │
├─────────────────────────────────────────────────────────────┤
│ 🟢 15:30:22  nginx updated to 1.25.4              [View]   │
│ 🟡 15:28:10  postgres update queued (window: 02:00-04:00)  │
│ 🔴 15:25:44  redis update failed - rolled back    [Debug]  │
│ 🟢 15:20:00  Scan completed - 3 updates available          │
└─────────────────────────────────────────────────────────────┘
```

### 1.3 Update Timeline Chart
- Interactive chart showing updates over time
- Filter by: Success, Failed, Rollback
- Hover for details

### 1.4 Container Health Grid
- Visual grid of all containers
- Color-coded by update status
- Quick actions on hover

---

## 📦 Phase 2: Container Management

### 2.1 Container List View
| Column | Description |
|--------|-------------|
| Status | Running/Stopped indicator |
| Name | Container name with link to details |
| Image | Current image:tag |
| Update Status | ✅ Up-to-date / 🔄 Update available / ⏳ Queued |
| Mode | Auto / Notify / Manual / Disabled |
| Last Updated | Time since last update |
| Health | Health check status |
| Actions | Update, Logs, Settings, More... |

### 2.2 Container Detail View
```
┌─────────────────────────────────────────────────────────────┐
│ 📦 nginx-proxy                                              │
│ nginx:1.25.3 → 1.25.4 available                    [Update] │
├─────────────────────────────────────────────────────────────┤
│ [Overview] [Logs] [Environment] [Networks] [Update History] │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│ ┌─ Update Policy ──────────────────────────────────────┐   │
│ │ Mode: [Auto ▼]     Constraint: [~1.25 ▼]             │   │
│ │ Window: Mon-Fri 02:00-04:00 (America/New_York)       │   │
│ │ Health Check: HTTP /health (30s timeout)              │   │
│ │ Rollback: Enabled (on health failure)                 │   │
│ └──────────────────────────────────────────────────────┘   │
│                                                             │
│ ┌─ Container Info ─────────────────────────────────────┐   │
│ │ ID: abc123def456...                                  │   │
│ │ Created: 2024-01-15 10:30:00                         │   │
│ │ Host: production-server-01                           │   │
│ │ Networks: frontend, backend                          │   │
│ │ Ports: 80:80, 443:443                                │   │
│ └──────────────────────────────────────────────────────┘   │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

### 2.3 Container Logs Viewer
- Real-time log streaming (WebSocket)
- Search/filter logs
- Download logs
- Timestamp toggle
- Auto-scroll with pause

### 2.4 Bulk Actions
- Select multiple containers
- Bulk update, enable/disable auto-update
- Bulk policy changes

---

## 🖼️ Phase 3: Image Management

### 3.1 Image List
| Column | Description |
|--------|-------------|
| Image | Repository:tag |
| Digest | Short digest with copy button |
| Size | Image size |
| Created | Image creation date |
| Containers | # of containers using this image |
| Registry | Source registry |
| Actions | Pull update, Remove unused |

### 3.2 Registry Browser
- Browse images from connected registries
- Search across registries
- View available tags with dates
- Compare local vs remote digests

### 3.3 Cleanup Manager
- Show unused/dangling images
- Disk space visualization
- One-click cleanup with confirmation
- Cleanup history

---

## 🔄 Phase 4: Update Management

### 4.1 Update Queue
```
┌─────────────────────────────────────────────────────────────┐
│ 🔄 Update Queue                               [Process All] │
├─────────────────────────────────────────────────────────────┤
│ ⏳ Waiting for Window (3)                                   │
│   ├─ postgres:15.4 → 15.5     Window: 02:00-04:00  [Force] │
│   ├─ mysql:8.0.35 → 8.0.36    Window: 02:00-04:00  [Force] │
│   └─ redis:7.2.3 → 7.2.4      Window: 02:00-04:00  [Force] │
│                                                             │
│ 🚫 Paused (1)                                               │
│   └─ mongo:6.0.12 → 7.0.0     Major version skip  [Allow]  │
│                                                             │
│ ⚡ Ready Now (2)                                            │
│   ├─ nginx:1.25.3 → 1.25.4                        [Update] │
│   └─ traefik:2.10.6 → 2.10.7                      [Update] │
└─────────────────────────────────────────────────────────────┘
```

### 4.2 Update History
- Full audit log of all updates
- Filter by container, status, date range
- Export to CSV/JSON
- Detailed view with:
  - Before/after image digests
  - Duration
  - Health check results
  - Rollback status

### 4.3 Update in Progress View
```
┌─────────────────────────────────────────────────────────────┐
│ 🔄 Updating: nginx-proxy                                    │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  ✅ Pre-update hook         ████████████████████ 100%      │
│  ✅ Pull new image          ████████████████████ 100%      │
│  ✅ Stop container          ████████████████████ 100%      │
│  ✅ Create new container    ████████████████████ 100%      │
│  🔄 Health check            ████████░░░░░░░░░░░░  45%      │
│  ⏳ Post-update hook        ░░░░░░░░░░░░░░░░░░░░   0%      │
│                                                             │
│  [Cancel] [View Logs]                                       │
└─────────────────────────────────────────────────────────────┘
```

### 4.4 Rollback Manager
- List of available rollback points
- One-click rollback
- Rollback confirmation with diff view
- Automatic rollback settings

---

## ⏰ Phase 5: Schedule Management

### 5.1 Update Windows
```
┌─────────────────────────────────────────────────────────────┐
│ ⏰ Update Windows                                   [+ New] │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  ┌─ maintenance-window ────────────────────────────────┐   │
│  │ Mon Tue Wed Thu Fri Sat Sun                         │   │
│  │ [█] [█] [█] [█] [█] [ ] [ ]                         │   │
│  │                                                     │   │
│  │ 00:00 ░░░░░░░░████░░░░░░░░░░░░░░ 24:00            │   │
│  │            02:00-04:00                              │   │
│  │                                                     │   │
│  │ Timezone: America/New_York                          │   │
│  │ Containers: 12 using this window                    │   │
│  └─────────────────────────────────────────────────────┘   │
│                                                             │
│  ┌─ weekend-updates ───────────────────────────────────┐   │
│  │ Mon Tue Wed Thu Fri Sat Sun                         │   │
│  │ [ ] [ ] [ ] [ ] [ ] [█] [█]                         │   │
│  │                                                     │   │
│  │ 00:00 ░░░░░░░░░░░░░░░░░░████████ 24:00            │   │
│  │                        18:00-24:00                  │   │
│  └─────────────────────────────────────────────────────┘   │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

### 5.2 Calendar View
- Monthly/weekly calendar showing scheduled updates
- Drag-and-drop to reschedule
- Conflict detection

### 5.3 Blackout Periods
- Define no-update periods (holidays, freezes)
- Recurring blackouts
- Override options

---

## 🔔 Phase 6: Notifications & Webhooks

### 6.1 Notification Channels
```
┌─────────────────────────────────────────────────────────────┐
│ 🔔 Notification Channels                            [+ Add] │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  ┌─ Slack - #devops ──────────────────────── [Test] [✏️] │
│  │ Events: update_completed, update_failed, rollback      │
│  │ Status: ✅ Connected (last: 5 min ago)                 │
│  └────────────────────────────────────────────────────────┘│
│                                                             │
│  ┌─ Webhook - PagerDuty ──────────────────── [Test] [✏️] │
│  │ Events: update_failed                                   │
│  │ Status: ✅ Connected (last: 2 hours ago)               │
│  └────────────────────────────────────────────────────────┘│
│                                                             │
│  ┌─ Email - team@example.com ─────────────── [Test] [✏️] │
│  │ Events: daily_summary                                   │
│  │ Status: ✅ Configured                                  │
│  └────────────────────────────────────────────────────────┘│
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

### 6.2 Webhook Designer
- Visual webhook payload builder
- Custom headers configuration
- Secret/signature configuration
- Test with sample payloads

### 6.3 Notification History
- Log of all sent notifications
- Delivery status (sent, failed, retrying)
- Payload inspection
- Retry failed notifications

---

## 🏢 Phase 7: Registry Management

### 7.1 Registry List
| Registry | Type | Status | Images | Actions |
|----------|------|--------|--------|---------|
| Docker Hub | Public | ✅ Connected | 45 | Edit, Test |
| gcr.io/myproject | GCR | ✅ Connected | 12 | Edit, Test |
| registry.example.com | Private | ⚠️ Auth expiring | 8 | Edit, Renew |

### 7.2 Registry Configuration
- Connection test
- Credential management (with secrets masking)
- Rate limit monitoring
- Pull statistics

### 7.3 Image Sync Status
- Show sync status per registry
- Last check time
- Errors/warnings

---

## 📋 Phase 8: Logs & Audit

### 8.1 System Logs
- Application logs with level filtering
- Search and filter
- Download/export
- Log retention settings

### 8.2 Audit Trail
| Time | User/System | Action | Target | Details |
|------|-------------|--------|--------|---------|
| 15:30 | System | Update | nginx | 1.25.3 → 1.25.4 |
| 15:28 | admin | Config | postgres | Changed mode to auto |
| 15:20 | System | Scan | - | Found 3 updates |

### 8.3 Events Timeline
- Visual timeline of all system events
- Filter by event type
- Drill-down to details

---

## ⚙️ Phase 9: Settings

### 9.1 General Settings
- Scan interval
- Default update policy
- Label prefix configuration
- Cleanup settings

### 9.2 Host Management
- List connected Docker hosts
- Add/remove hosts
- Connection status
- Per-host settings

### 9.3 Security Settings
- API authentication (if enabled)
- Webhook secrets
- TLS configuration

### 9.4 Backup & Restore
- Export configuration
- Import configuration
- Database backup

---

## 🎨 Phase 10: UI/UX Enhancements

### 10.1 Dark/Light Theme
- System preference detection
- Manual toggle
- Custom accent colors

### 10.2 Responsive Design
- Mobile-friendly views
- Touch-optimized controls
- Progressive Web App (PWA) support

### 10.3 Keyboard Shortcuts
| Shortcut | Action |
|----------|--------|
| `g d` | Go to Dashboard |
| `g c` | Go to Containers |
| `g u` | Go to Updates |
| `?` | Show shortcuts |
| `/` | Focus search |
| `r` | Refresh current view |

### 10.4 Real-time Updates
- WebSocket for live data
- Optimistic UI updates
- Connection status indicator

### 10.5 Accessibility
- ARIA labels
- Keyboard navigation
- Screen reader support
- High contrast mode

---

## 🛠️ Technical Implementation

### Frontend Stack
- **Framework**: React 18 with TypeScript
- **State Management**: TanStack Query (React Query) for server state
- **Routing**: React Router v6
- **Styling**: Tailwind CSS with custom design system
- **Charts**: Recharts or Chart.js
- **Icons**: Lucide React
- **Tables**: TanStack Table
- **Forms**: React Hook Form + Zod validation
- **WebSocket**: Native WebSocket with reconnection logic
- **Date/Time**: date-fns with timezone support

### API Requirements
New endpoints needed:
```
GET  /api/v1/dashboard/stats
GET  /api/v1/dashboard/activity
WS   /api/v1/ws/events

GET  /api/v1/containers
GET  /api/v1/containers/:id
GET  /api/v1/containers/:id/logs
POST /api/v1/containers/:id/update
POST /api/v1/containers/:id/rollback
PATCH /api/v1/containers/:id/policy

GET  /api/v1/images
DELETE /api/v1/images/:id
POST /api/v1/images/cleanup

GET  /api/v1/updates/queue
GET  /api/v1/updates/history
POST /api/v1/updates/queue/:id/force
DELETE /api/v1/updates/queue/:id

GET  /api/v1/schedules
POST /api/v1/schedules
PUT  /api/v1/schedules/:id
DELETE /api/v1/schedules/:id

GET  /api/v1/webhooks
POST /api/v1/webhooks
PUT  /api/v1/webhooks/:id
DELETE /api/v1/webhooks/:id
POST /api/v1/webhooks/:id/test
GET  /api/v1/webhooks/logs

GET  /api/v1/registries
POST /api/v1/registries
PUT  /api/v1/registries/:id
DELETE /api/v1/registries/:id
POST /api/v1/registries/:id/test

GET  /api/v1/logs
GET  /api/v1/audit

GET  /api/v1/settings
PUT  /api/v1/settings

GET  /api/v1/hosts
POST /api/v1/hosts
DELETE /api/v1/hosts/:id
```

---

## 📅 Implementation Phases

### Phase 1: Foundation (Week 1-2)
- [ ] Set up component library with design system
- [ ] Implement new navigation structure
- [ ] Enhanced dashboard with stats cards
- [ ] Live activity feed

### Phase 2: Container Management (Week 3-4)
- [ ] Enhanced container list with filters
- [ ] Container detail view
- [ ] Real-time log viewer
- [ ] Policy editor

### Phase 3: Update Management (Week 5-6)
- [ ] Update queue view
- [ ] Update history with filters
- [ ] Progress tracking
- [ ] Rollback management

### Phase 4: Scheduling (Week 7)
- [ ] Update windows editor
- [ ] Calendar view
- [ ] Blackout periods

### Phase 5: Notifications (Week 8)
- [ ] Notification channels management
- [ ] Webhook designer
- [ ] Notification history

### Phase 6: Polish (Week 9-10)
- [ ] Settings pages
- [ ] Registry management
- [ ] Dark/light theme
- [ ] Keyboard shortcuts
- [ ] PWA support

---

## 📸 Mockup Reference

The dashboard should feel like a blend of:
- **Portainer**: Navigation structure, container management UX
- **Grafana**: Dashboard widgets, time-series visualizations
- **GitHub Actions**: Update progress tracking, logs viewer
- **Linear**: Clean, minimal design, keyboard shortcuts

---

## 🎯 Success Metrics

- Time to find update status: < 3 seconds
- Time to trigger manual update: < 5 seconds
- Time to configure new container policy: < 30 seconds
- Dashboard load time: < 2 seconds
- Mobile usability score: > 90
