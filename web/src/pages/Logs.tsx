import { useState, useRef } from 'react';
import { 
  Download, 
  Trash2, 
  Search,
  Pause,
  Play,
} from 'lucide-react';
import { Card } from '../components/ui/Card';
import { Button } from '../components/ui/Button';
import { Badge } from '../components/ui/Badge';
import { Input } from '../components/ui/Input';
import { Select } from '../components/ui/Select';
import { Tabs, TabsList, TabsTrigger, TabsContent } from '../components/ui/Tabs';

export function Logs() {
  const [activeTab, setActiveTab] = useState('system');
  const [isPaused, setIsPaused] = useState(false);
  const [filter, setFilter] = useState('all');
  const [search, setSearch] = useState('');
  const logContainerRef = useRef<HTMLDivElement>(null);

  // Mock log data
  const systemLogs = [
    { id: 1, timestamp: '2026-01-19 15:30:22', level: 'info', message: 'Starting container scan...', source: 'daemon' },
    { id: 2, timestamp: '2026-01-19 15:30:23', level: 'info', message: 'Found 15 running containers', source: 'scanner' },
    { id: 3, timestamp: '2026-01-19 15:30:24', level: 'info', message: 'Checking nginx:1.25.3 for updates', source: 'registry' },
    { id: 4, timestamp: '2026-01-19 15:30:25', level: 'info', message: 'New version available: nginx:1.25.4', source: 'registry' },
    { id: 5, timestamp: '2026-01-19 15:30:26', level: 'warn', message: 'Rate limit approaching for Docker Hub', source: 'registry' },
    { id: 6, timestamp: '2026-01-19 15:30:27', level: 'info', message: 'Update queued for nginx (outside window)', source: 'scheduler' },
    { id: 7, timestamp: '2026-01-19 15:30:28', level: 'info', message: 'Checking postgres:15.4 for updates', source: 'registry' },
    { id: 8, timestamp: '2026-01-19 15:30:29', level: 'info', message: 'postgres is up to date', source: 'registry' },
    { id: 9, timestamp: '2026-01-19 15:30:30', level: 'error', message: 'Failed to connect to registry.example.com', source: 'registry' },
    { id: 10, timestamp: '2026-01-19 15:30:31', level: 'info', message: 'Scan completed. 3 updates available.', source: 'daemon' },
  ];

  const auditLogs = [
    { id: 1, timestamp: '2026-01-19 15:30:00', action: 'update', target: 'nginx', user: 'system', details: 'Updated from 1.25.3 to 1.25.4' },
    { id: 2, timestamp: '2026-01-19 15:25:00', action: 'config', target: 'postgres', user: 'admin', details: 'Changed mode from notify to auto' },
    { id: 3, timestamp: '2026-01-19 15:20:00', action: 'rollback', target: 'redis', user: 'system', details: 'Rolled back due to health check failure' },
    { id: 4, timestamp: '2026-01-19 15:15:00', action: 'scan', target: '-', user: 'system', details: 'Manual scan triggered' },
  ];

  const levelColors = {
    info: 'text-cyan-400',
    warn: 'text-amber-400',
    error: 'text-red-400',
    debug: 'text-slate-400',
  };

  const filteredLogs = systemLogs.filter(log => {
    if (filter !== 'all' && log.level !== filter) return false;
    if (search && !log.message.toLowerCase().includes(search.toLowerCase())) return false;
    return true;
  });

  return (
    <div className="space-y-6 animate-fade-in">
      {/* Header */}
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div>
          <h1 className="text-2xl lg:text-3xl font-bold text-white">Logs</h1>
          <p className="mt-1 text-slate-400">System logs and audit trail</p>
        </div>
        <div className="flex gap-3">
          <Button variant="secondary" icon={<Download className="w-4 h-4" />}>
            Export
          </Button>
          <Button variant="secondary" icon={<Trash2 className="w-4 h-4" />}>
            Clear
          </Button>
        </div>
      </div>

      {/* Tabs */}
      <Tabs value={activeTab} onValueChange={setActiveTab}>
        <TabsList>
          <TabsTrigger value="system">System Logs</TabsTrigger>
          <TabsTrigger value="audit">Audit Trail</TabsTrigger>
        </TabsList>

        <TabsContent value="system">
          <Card padding="none">
            {/* Log Controls */}
            <div className="flex flex-col sm:flex-row gap-4 p-4 border-b border-slate-800">
              <div className="flex-1">
                <Input
                  placeholder="Search logs..."
                  value={search}
                  onChange={(e) => setSearch(e.target.value)}
                  icon={<Search className="w-4 h-4" />}
                />
              </div>
              <div className="flex gap-2">
                <Select value={filter} onChange={(e) => setFilter(e.target.value)}>
                  <option value="all">All Levels</option>
                  <option value="info">Info</option>
                  <option value="warn">Warning</option>
                  <option value="error">Error</option>
                  <option value="debug">Debug</option>
                </Select>
                <Button
                  variant="secondary"
                  icon={isPaused ? <Play className="w-4 h-4" /> : <Pause className="w-4 h-4" />}
                  onClick={() => setIsPaused(!isPaused)}
                >
                  {isPaused ? 'Resume' : 'Pause'}
                </Button>
              </div>
            </div>

            {/* Log Output */}
            <div
              ref={logContainerRef}
              className="h-96 overflow-y-auto font-mono text-sm bg-slate-950"
            >
              {filteredLogs.map((log) => (
                <div
                  key={log.id}
                  className="log-line flex gap-4 hover:bg-slate-800/50 px-4 py-1"
                >
                  <span className="log-timestamp text-slate-500 shrink-0">{log.timestamp}</span>
                  <span className={`${levelColors[log.level as keyof typeof levelColors]} uppercase w-12 shrink-0`}>
                    {log.level}
                  </span>
                  <span className="text-slate-400 shrink-0">[{log.source}]</span>
                  <span className="text-slate-200">{log.message}</span>
                </div>
              ))}
            </div>

            {/* Log Footer */}
            <div className="flex items-center justify-between px-4 py-2 border-t border-slate-800 text-sm text-slate-500">
              <span>Showing {filteredLogs.length} of {systemLogs.length} entries</span>
              <span className="flex items-center gap-2">
                {isPaused ? (
                  <Badge variant="warning">Paused</Badge>
                ) : (
                  <Badge variant="success" dot>Live</Badge>
                )}
              </span>
            </div>
          </Card>
        </TabsContent>

        <TabsContent value="audit">
          <Card padding="none">
            <div className="overflow-x-auto">
              <table className="w-full">
                <thead>
                  <tr className="border-b border-slate-800">
                    <th className="text-left px-6 py-4 text-sm font-medium text-slate-400">Time</th>
                    <th className="text-left px-6 py-4 text-sm font-medium text-slate-400">Action</th>
                    <th className="text-left px-6 py-4 text-sm font-medium text-slate-400">Target</th>
                    <th className="text-left px-6 py-4 text-sm font-medium text-slate-400">User</th>
                    <th className="text-left px-6 py-4 text-sm font-medium text-slate-400">Details</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-slate-800">
                  {auditLogs.map((log) => (
                    <tr key={log.id} className="hover:bg-slate-800/50 transition-colors">
                      <td className="px-6 py-4 text-sm text-slate-400 font-mono">{log.timestamp}</td>
                      <td className="px-6 py-4">
                        <Badge
                          variant={
                            log.action === 'update' ? 'success' :
                            log.action === 'rollback' ? 'warning' :
                            log.action === 'config' ? 'info' : 'default'
                          }
                        >
                          {log.action}
                        </Badge>
                      </td>
                      <td className="px-6 py-4 text-sm text-white">{log.target}</td>
                      <td className="px-6 py-4 text-sm text-slate-400">{log.user}</td>
                      <td className="px-6 py-4 text-sm text-slate-400">{log.details}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </Card>
        </TabsContent>
      </Tabs>
    </div>
  );
}
