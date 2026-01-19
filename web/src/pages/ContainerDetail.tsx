import { useState } from 'react';
import { useParams, Link } from 'react-router-dom';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { 
  Container as ContainerIcon, 
  ArrowLeft,
  RefreshCw, 
  ArrowUpCircle, 
  Network,
  HardDrive,
  RotateCcw,
  Play,
  Square,
  Terminal as TerminalIcon,
  Folder
} from 'lucide-react';
import { api } from '../services/api';
import { Card, CardHeader, CardTitle, CardContent } from '../components/ui/Card';
import { Button } from '../components/ui/Button';
import { Badge } from '../components/ui/Badge';
import { Tabs, TabsList, TabsTrigger, TabsContent } from '../components/ui/Tabs';
import { Select } from '../components/ui/Select';
import { Input } from '../components/ui/Input';
import { StatusIndicator } from '../components/ui/StatusIndicator';
import { LogViewer } from '../components/LogViewer';
import { EnvEditor } from '../components/EnvEditor';
import { Terminal } from '../components/Terminal';
import { format } from 'date-fns';

export function ContainerDetail() {
  const { id } = useParams<{ id: string }>();
  const [activeTab, setActiveTab] = useState('overview');
  const [showTerminal, setShowTerminal] = useState(false);
  const queryClient = useQueryClient();

  const { data: container, isLoading, error } = useQuery({
    queryKey: ['container', id],
    queryFn: () => api.getContainer(id!),
    enabled: !!id,
  });

  const updateMutation = useMutation({
    mutationFn: () => api.updateContainer(id!),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['container', id] }),
  });

  const startMutation = useMutation({
    mutationFn: () => api.startContainer(id!),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['container', id] }),
  });

  const stopMutation = useMutation({
    mutationFn: () => api.stopContainer(id!),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['container', id] }),
  });

  const restartMutation = useMutation({
    mutationFn: () => api.restartContainer(id!),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['container', id] }),
  });

  if (isLoading) {
    return (
      <div className="flex items-center justify-center h-64">
        <RefreshCw className="w-8 h-8 text-cyan-400 animate-spin" />
      </div>
    );
  }

  if (error || !container) {
    return (
      <div className="text-center py-12">
        <ContainerIcon className="w-12 h-12 mx-auto mb-3 text-slate-600" />
        <p className="text-white font-medium">Container not found</p>
        <Link to="/containers" className="text-cyan-400 hover:text-cyan-300 text-sm mt-2 inline-block">
          ← Back to containers
        </Link>
      </div>
    );
  }

  const hasUpdate = container.labels?.update_available;
  const isRunning = container.state === 'running';

  return (
    <div className="space-y-6 animate-fade-in">
      {/* Header */}
      <div className="flex flex-col sm:flex-row sm:items-start sm:justify-between gap-4">
        <div className="flex items-start gap-4">
          <Link
            to="/containers"
            className="p-2 text-slate-400 hover:text-white hover:bg-slate-800 rounded-lg transition-colors"
          >
            <ArrowLeft className="w-5 h-5" />
          </Link>
          <div>
            <div className="flex items-center gap-3 flex-wrap">
              <h1 className="text-2xl lg:text-3xl font-bold text-white">{container.name}</h1>
              <StatusIndicator 
                status={isRunning ? 'online' : 'offline'} 
                label={container.state} 
              />
            </div>
            <p className="mt-1 text-slate-400 font-mono text-sm">{container.image}</p>
            {container.stack && (
              <div className="flex items-center gap-2 mt-2">
                <Folder className="w-4 h-4 text-purple-400" />
                <Badge variant="purple">{container.stack.name}</Badge>
                <span className="text-xs text-slate-500">{container.stack.type}</span>
              </div>
            )}
          </div>
        </div>
        <div className="flex gap-2 flex-wrap">
          {isRunning ? (
            <>
              <Button
                variant="secondary"
                icon={<Square className="w-4 h-4" />}
                onClick={() => stopMutation.mutate()}
                loading={stopMutation.isPending}
              >
                Stop
              </Button>
              <Button
                variant="secondary"
                icon={<RotateCcw className="w-4 h-4" />}
                onClick={() => restartMutation.mutate()}
                loading={restartMutation.isPending}
              >
                Restart
              </Button>
              <Button
                variant="secondary"
                icon={<TerminalIcon className="w-4 h-4" />}
                onClick={() => setShowTerminal(true)}
              >
                Terminal
              </Button>
            </>
          ) : (
            <Button
              variant="success"
              icon={<Play className="w-4 h-4" />}
              onClick={() => startMutation.mutate()}
              loading={startMutation.isPending}
            >
              Start
            </Button>
          )}
          {hasUpdate && isRunning && (
            <Button
              icon={<ArrowUpCircle className="w-4 h-4" />}
              loading={updateMutation.isPending}
              onClick={() => updateMutation.mutate()}
            >
              Update Now
            </Button>
          )}
        </div>
      </div>

      {/* Update Status Banner */}
      {hasUpdate && (
        <Card className="bg-amber-500/10 border-amber-500/30">
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-4">
              <div className="p-3 rounded-xl bg-amber-500/20">
                <ArrowUpCircle className="w-6 h-6 text-amber-400" />
              </div>
              <div>
                <p className="font-medium text-white">Update Available</p>
                <p className="text-sm text-amber-400/80">
                  New version detected. Review and update when ready.
                </p>
              </div>
            </div>
            <Badge variant="warning" size="md">Pending Update</Badge>
          </div>
        </Card>
      )}

      {/* Tabs */}
      <Tabs value={activeTab} onValueChange={setActiveTab}>
        <TabsList>
          <TabsTrigger value="overview">Overview</TabsTrigger>
          <TabsTrigger value="logs">Logs</TabsTrigger>
          <TabsTrigger value="environment">Environment</TabsTrigger>
          <TabsTrigger value="policy">Update Policy</TabsTrigger>
          <TabsTrigger value="history">History</TabsTrigger>
        </TabsList>

        <TabsContent value="overview">
          <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
            {/* Container Info */}
            <Card>
              <CardHeader>
                <CardTitle>Container Info</CardTitle>
              </CardHeader>
              <CardContent>
                <div className="space-y-4">
                  <InfoRow label="Container ID" value={container.id.slice(0, 12)} mono />
                  <InfoRow label="Full ID" value={container.id} mono className="text-xs" />
                  <InfoRow label="Image" value={container.image} mono />
                  <InfoRow label="Image ID" value={container.image_id?.slice(7, 19) || 'N/A'} mono />
                  <InfoRow label="State" value={
                    <StatusIndicator status={isRunning ? 'online' : 'offline'} label={container.state} />
                  } />
                  <InfoRow label="Host" value={container.host} />
                  <InfoRow 
                    label="Created" 
                    value={container.created ? format(new Date(container.created), 'PPpp') : 'N/A'} 
                  />
                </div>
              </CardContent>
            </Card>

            {/* Stack Info */}
            {container.stack && (
              <Card>
                <CardHeader>
                  <CardTitle className="flex items-center gap-2">
                    <Folder className="w-5 h-5 text-purple-400" />
                    Stack Information
                  </CardTitle>
                </CardHeader>
                <CardContent>
                  <div className="space-y-4">
                    <InfoRow label="Stack Name" value={container.stack.name} />
                    <InfoRow label="Service" value={container.stack.service} />
                    <InfoRow label="Type" value={
                      <Badge variant={container.stack.type === 'compose' ? 'info' : 'purple'}>
                        {container.stack.type}
                      </Badge>
                    } />
                    {container.stack.project_dir && (
                      <InfoRow label="Project Directory" value={container.stack.project_dir} mono className="text-xs" />
                    )}
                    {container.stack.config_files && (
                      <InfoRow label="Config Files" value={container.stack.config_files} mono className="text-xs" />
                    )}
                  </div>
                </CardContent>
              </Card>
            )}

            {/* Networks */}
            <Card>
              <CardHeader>
                <CardTitle className="flex items-center gap-2">
                  <Network className="w-5 h-5 text-cyan-400" />
                  Networks
                </CardTitle>
              </CardHeader>
              <CardContent>
                {container.networks && container.networks.length > 0 ? (
                  <div className="space-y-2">
                    {container.networks.map((network) => (
                      <div key={network} className="flex items-center gap-3 p-3 bg-slate-800/50 rounded-lg">
                        <Network className="w-4 h-4 text-slate-400" />
                        <span className="text-white">{network}</span>
                      </div>
                    ))}
                  </div>
                ) : (
                  <p className="text-slate-500 text-sm">No networks attached</p>
                )}
              </CardContent>
            </Card>

            {/* Ports & Mounts */}
            <Card>
              <CardHeader>
                <CardTitle className="flex items-center gap-2">
                  <HardDrive className="w-5 h-5 text-purple-400" />
                  Ports & Mounts
                </CardTitle>
              </CardHeader>
              <CardContent>
                {/* Ports */}
                {container.ports && container.ports.length > 0 && (
                  <div className="mb-4">
                    <p className="text-xs text-slate-500 mb-2">Ports</p>
                    <div className="flex flex-wrap gap-2">
                      {container.ports.map((port, i) => (
                        <Badge key={i} variant="info">
                          {port.host_port}:{port.container_port}/{port.protocol}
                        </Badge>
                      ))}
                    </div>
                  </div>
                )}

                {/* Mounts */}
                {container.mounts && container.mounts.length > 0 && (
                  <div>
                    <p className="text-xs text-slate-500 mb-2">Mounts</p>
                    <div className="space-y-2">
                      {container.mounts.slice(0, 5).map((mount, i) => (
                        <div key={i} className="text-sm text-slate-400 font-mono p-2 bg-slate-800/50 rounded truncate">
                          {mount.source} → {mount.destination}
                        </div>
                      ))}
                      {container.mounts.length > 5 && (
                        <p className="text-xs text-slate-500">+{container.mounts.length - 5} more</p>
                      )}
                    </div>
                  </div>
                )}

                {(!container.ports?.length && !container.mounts?.length) && (
                  <p className="text-slate-500 text-sm">No ports or mounts configured</p>
                )}
              </CardContent>
            </Card>
          </div>
        </TabsContent>

        <TabsContent value="logs">
          {isRunning ? (
            <LogViewer
              containerId={container.id}
              containerName={container.name}
              onOpenTerminal={() => setShowTerminal(true)}
            />
          ) : (
            <Card>
              <div className="py-12 text-center">
                <ContainerIcon className="w-12 h-12 mx-auto mb-3 text-slate-600" />
                <p className="text-white font-medium">Container is not running</p>
                <p className="text-sm text-slate-500 mt-1">Start the container to view logs</p>
                <Button
                  className="mt-4"
                  icon={<Play className="w-4 h-4" />}
                  onClick={() => startMutation.mutate()}
                  loading={startMutation.isPending}
                >
                  Start Container
                </Button>
              </div>
            </Card>
          )}
        </TabsContent>

        <TabsContent value="environment">
          <EnvEditor envVars={container.env || []} readOnly />
        </TabsContent>

        <TabsContent value="policy">
          <PolicyEditor container={container} />
        </TabsContent>

        <TabsContent value="history">
          <UpdateHistoryTab containerId={container.id} />
        </TabsContent>
      </Tabs>

      {/* Terminal Modal */}
      {showTerminal && (
        <Terminal
          containerId={container.id}
          containerName={container.name}
          onClose={() => setShowTerminal(false)}
        />
      )}
    </div>
  );
}

function InfoRow({ label, value, mono, className }: { label: string; value: React.ReactNode; mono?: boolean; className?: string }) {
  return (
    <div className="flex items-center justify-between gap-4">
      <span className="text-sm text-slate-400 shrink-0">{label}</span>
      <span className={`text-sm text-white text-right truncate ${mono ? 'font-mono' : ''} ${className || ''}`}>{value}</span>
    </div>
  );
}

function PolicyEditor({ container }: { container: any }) {
  const mode = container.labels?.mode || container.labels?.config?.mode || 'notify';
  
  return (
    <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
      <Card>
        <CardHeader>
          <CardTitle>Update Settings</CardTitle>
        </CardHeader>
        <CardContent>
          <div className="space-y-4">
            <div>
              <label className="block text-sm font-medium text-slate-300 mb-2">Update Mode</label>
              <Select defaultValue={mode}>
                <option value="auto">Auto - Update automatically when available</option>
                <option value="notify">Notify - Send notification only</option>
                <option value="manual">Manual - No automatic action</option>
              </Select>
            </div>
            <div>
              <label className="block text-sm font-medium text-slate-300 mb-2">Version Constraint</label>
              <Select defaultValue="latest">
                <option value="latest">Latest - Any new version</option>
                <option value="~1.25">~1.25 - Patch updates only</option>
                <option value="^1.0">^1.0 - Minor updates only</option>
              </Select>
            </div>
          </div>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>Update Window</CardTitle>
        </CardHeader>
        <CardContent>
          <div className="space-y-4">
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
              <Select defaultValue="UTC">
                <option>UTC</option>
                <option>America/New_York</option>
                <option>America/Los_Angeles</option>
                <option>Europe/London</option>
              </Select>
            </div>
          </div>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>Health Check</CardTitle>
        </CardHeader>
        <CardContent>
          <div className="space-y-4">
            <div>
              <label className="block text-sm font-medium text-slate-300 mb-2">Type</label>
              <Select defaultValue="http">
                <option value="none">None</option>
                <option value="http">HTTP</option>
                <option value="tcp">TCP</option>
                <option value="command">Command</option>
              </Select>
            </div>
            <div>
              <label className="block text-sm font-medium text-slate-300 mb-2">Endpoint</label>
              <Input placeholder="http://localhost:8080/health" />
            </div>
            <div className="grid grid-cols-2 gap-4">
              <div>
                <label className="block text-sm font-medium text-slate-300 mb-2">Timeout (s)</label>
                <Input type="number" defaultValue="30" />
              </div>
              <div>
                <label className="block text-sm font-medium text-slate-300 mb-2">Retries</label>
                <Input type="number" defaultValue="3" />
              </div>
            </div>
          </div>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>Rollback Settings</CardTitle>
        </CardHeader>
        <CardContent>
          <div className="space-y-4">
            <div className="flex items-center justify-between p-3 bg-slate-800/50 rounded-lg">
              <div>
                <p className="text-sm font-medium text-white">Enable Rollback</p>
                <p className="text-xs text-slate-500">Keep previous image for rollback</p>
              </div>
              <input type="checkbox" defaultChecked className="rounded border-slate-600" />
            </div>
            <div className="flex items-center justify-between p-3 bg-slate-800/50 rounded-lg">
              <div>
                <p className="text-sm font-medium text-white">Auto-rollback on failure</p>
                <p className="text-xs text-slate-500">Rollback if health check fails</p>
              </div>
              <input type="checkbox" defaultChecked className="rounded border-slate-600" />
            </div>
          </div>
        </CardContent>
      </Card>
    </div>
  );
}

function UpdateHistoryTab({ containerId: _containerId }: { containerId: string }) {
  // Mock history data
  const history = [
    { id: '1', date: '2026-01-19T15:00:00Z', from: '1.25.3', to: '1.25.4', status: 'completed', duration: 45 },
    { id: '2', date: '2026-01-15T02:30:00Z', from: '1.25.2', to: '1.25.3', status: 'completed', duration: 38 },
    { id: '3', date: '2026-01-10T02:15:00Z', from: '1.25.1', to: '1.25.2', status: 'rolled_back', duration: 120 },
  ];

  return (
    <Card padding="none">
      <div className="overflow-x-auto">
        <table className="w-full">
          <thead>
            <tr className="border-b border-slate-800">
              <th className="text-left px-6 py-4 text-sm font-medium text-slate-400">Date</th>
              <th className="text-left px-6 py-4 text-sm font-medium text-slate-400">Update</th>
              <th className="text-left px-6 py-4 text-sm font-medium text-slate-400">Status</th>
              <th className="text-left px-6 py-4 text-sm font-medium text-slate-400">Duration</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-800">
            {history.map((item) => (
              <tr key={item.id} className="hover:bg-slate-800/50">
                <td className="px-6 py-4 text-sm text-slate-400">
                  {format(new Date(item.date), 'PPp')}
                </td>
                <td className="px-6 py-4 text-sm text-white font-mono">
                  {item.from} → {item.to}
                </td>
                <td className="px-6 py-4">
                  <Badge variant={item.status === 'completed' ? 'success' : 'warning'}>
                    {item.status}
                  </Badge>
                </td>
                <td className="px-6 py-4 text-sm text-slate-400">{item.duration}s</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </Card>
  );
}
