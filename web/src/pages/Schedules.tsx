import { useState } from 'react';
import { 
  Clock, 
  Plus, 
  Calendar,
  Edit2,
  Trash2,
  Container
} from 'lucide-react';
import { Card, CardHeader, CardTitle, CardContent } from '../components/ui/Card';
import { Button } from '../components/ui/Button';
import { Modal } from '../components/ui/Modal';
import { Input } from '../components/ui/Input';
import { Select } from '../components/ui/Select';

const DAYS = ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'];

export function Schedules() {
  const [showCreateModal, setShowCreateModal] = useState(false);

  // Mock data for update windows
  const windows = [
    {
      id: '1',
      name: 'maintenance-window',
      days: ['Mon', 'Tue', 'Wed', 'Thu', 'Fri'],
      start: '02:00',
      end: '04:00',
      timezone: 'America/New_York',
      containersCount: 12,
    },
    {
      id: '2',
      name: 'weekend-updates',
      days: ['Sat', 'Sun'],
      start: '18:00',
      end: '23:59',
      timezone: 'America/New_York',
      containersCount: 5,
    },
  ];

  return (
    <div className="space-y-6 animate-fade-in">
      {/* Header */}
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div>
          <h1 className="text-2xl lg:text-3xl font-bold text-white">Schedules</h1>
          <p className="mt-1 text-slate-400">Configure update windows and blackout periods</p>
        </div>
        <Button icon={<Plus className="w-4 h-4" />} onClick={() => setShowCreateModal(true)}>
          New Window
        </Button>
      </div>

      {/* Update Windows */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        {windows.map((window) => (
          <Card key={window.id}>
            <CardHeader>
              <div className="flex items-center gap-3">
                <div className="p-2 rounded-lg bg-cyan-500/10 border border-cyan-500/20">
                  <Clock className="w-5 h-5 text-cyan-400" />
                </div>
                <div>
                  <CardTitle className="text-base">{window.name}</CardTitle>
                  <p className="text-xs text-slate-500">{window.timezone}</p>
                </div>
              </div>
              <div className="flex gap-2">
                <Button size="sm" variant="ghost" icon={<Edit2 className="w-4 h-4" />} />
                <Button size="sm" variant="ghost" icon={<Trash2 className="w-4 h-4 text-red-400" />} />
              </div>
            </CardHeader>
            <CardContent>
              {/* Days */}
              <div className="mb-4">
                <p className="text-xs text-slate-500 mb-2">Active Days</p>
                <div className="flex gap-1">
                  {DAYS.map((day) => (
                    <span
                      key={day}
                      className={`w-10 h-8 flex items-center justify-center rounded text-xs font-medium ${
                        window.days.includes(day)
                          ? 'bg-cyan-500/20 text-cyan-400 border border-cyan-500/30'
                          : 'bg-slate-800 text-slate-500'
                      }`}
                    >
                      {day}
                    </span>
                  ))}
                </div>
              </div>

              {/* Time Range Visualization */}
              <div className="mb-4">
                <p className="text-xs text-slate-500 mb-2">Time Range</p>
                <div className="relative h-8 bg-slate-800 rounded-lg overflow-hidden">
                  <div
                    className="absolute top-0 h-full bg-cyan-500/30"
                    style={{
                      left: `${(parseInt(window.start.split(':')[0]) / 24) * 100}%`,
                      width: `${((parseInt(window.end.split(':')[0]) - parseInt(window.start.split(':')[0])) / 24) * 100}%`,
                    }}
                  />
                  <div className="absolute inset-0 flex items-center justify-center text-sm text-white font-medium">
                    {window.start} - {window.end}
                  </div>
                </div>
                <div className="flex justify-between text-xs text-slate-600 mt-1">
                  <span>00:00</span>
                  <span>12:00</span>
                  <span>24:00</span>
                </div>
              </div>

              {/* Containers using this window */}
              <div className="flex items-center gap-2 text-sm text-slate-400">
                <Container className="w-4 h-4" />
                <span>{window.containersCount} containers using this window</span>
              </div>
            </CardContent>
          </Card>
        ))}
      </div>

      {/* Calendar View Placeholder */}
      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            <Calendar className="w-5 h-5 text-cyan-400" />
            Scheduled Updates
          </CardTitle>
        </CardHeader>
        <CardContent>
          <div className="h-64 flex items-center justify-center text-slate-500">
            <div className="text-center">
              <Calendar className="w-12 h-12 mx-auto mb-3 opacity-50" />
              <p>Calendar view coming soon</p>
              <p className="text-sm text-slate-600 mt-1">
                View and manage scheduled updates in a calendar format
              </p>
            </div>
          </div>
        </CardContent>
      </Card>

      {/* Create Modal */}
      <Modal
        isOpen={showCreateModal}
        onClose={() => setShowCreateModal(false)}
        title="Create Update Window"
        size="lg"
      >
        <div className="space-y-4">
          <div>
            <label className="block text-sm font-medium text-slate-300 mb-2">Window Name</label>
            <Input placeholder="e.g., maintenance-window" />
          </div>
          <div className="grid grid-cols-2 gap-4">
            <div>
              <label className="block text-sm font-medium text-slate-300 mb-2">Start Time</label>
              <Input type="time" defaultValue="02:00" />
            </div>
            <div>
              <label className="block text-sm font-medium text-slate-300 mb-2">End Time</label>
              <Input type="time" defaultValue="04:00" />
            </div>
          </div>
          <div>
            <label className="block text-sm font-medium text-slate-300 mb-2">Timezone</label>
            <Select>
              <option>America/New_York</option>
              <option>America/Los_Angeles</option>
              <option>Europe/London</option>
              <option>UTC</option>
            </Select>
          </div>
          <div>
            <label className="block text-sm font-medium text-slate-300 mb-2">Active Days</label>
            <div className="flex gap-2">
              {DAYS.map((day) => (
                <button
                  key={day}
                  className="w-12 h-10 rounded-lg bg-slate-800 text-slate-400 hover:bg-cyan-500/20 hover:text-cyan-400 transition-colors text-sm font-medium"
                >
                  {day}
                </button>
              ))}
            </div>
          </div>
          <div className="flex justify-end gap-3 pt-4">
            <Button variant="ghost" onClick={() => setShowCreateModal(false)}>Cancel</Button>
            <Button>Create Window</Button>
          </div>
        </div>
      </Modal>
    </div>
  );
}
