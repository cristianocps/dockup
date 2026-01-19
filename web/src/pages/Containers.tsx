import { useState, useMemo } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { Link } from 'react-router-dom';
import { 
  Container as ContainerIcon, 
  RefreshCw, 
  ArrowUpCircle, 
  CheckCircle,
  Search,
  Settings,
  Play,
  Square,
  RotateCcw,
  Layers,
  List,
  ChevronRight,
  ChevronDown,
  Eye,
  EyeOff,
  Folder,
  Shield,
  ExternalLink
} from 'lucide-react';
import clsx from 'clsx';
import { api, Container } from '../services/api';
import { Card } from '../components/ui/Card';
import { Button } from '../components/ui/Button';
import { Badge } from '../components/ui/Badge';
import { Input } from '../components/ui/Input';
import { StatusIndicator } from '../components/ui/StatusIndicator';

type FilterType = 'all' | 'running' | 'stopped' | 'updates' | 'auto' | 'notify';
type ViewMode = 'list' | 'stack';

interface StackGroup {
  name: string;
  type: 'compose' | 'swarm';
  containers: Container[];
  projectDir?: string;
  managed?: boolean;
  managedId?: string;
}

export function Containers() {
  const [filter, setFilter] = useState<FilterType>('all');
  const [search, setSearch] = useState('');
  const [selectedContainers, setSelectedContainers] = useState<string[]>([]);
  const [showStopped, setShowStopped] = useState(true);
  const [viewMode, setViewMode] = useState<ViewMode>('list');
  const [expandedStacks, setExpandedStacks] = useState<Set<string>>(new Set());
  const queryClient = useQueryClient();

  const { data: containers, isLoading, refetch } = useQuery({
    queryKey: ['containers', showStopped],
    queryFn: () => showStopped ? api.getAllContainers() : api.getContainers(),
    refetchInterval: 30000,
  });

  // Fetch stacks to get managed info
  const { data: stacks } = useQuery({
    queryKey: ['stacks'],
    queryFn: api.getStacks,
    refetchInterval: 60000,
  });

  const updateMutation = useMutation({
    mutationFn: (containerId: string) => api.updateContainer(containerId),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['containers'] }),
  });

  const startMutation = useMutation({
    mutationFn: (containerId: string) => api.startContainer(containerId),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['containers'] }),
  });

  const stopMutation = useMutation({
    mutationFn: (containerId: string) => api.stopContainer(containerId),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['containers'] }),
  });

  const restartMutation = useMutation({
    mutationFn: (containerId: string) => api.restartContainer(containerId),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['containers'] }),
  });

  // Track which stack is currently loading
  const [loadingStack, setLoadingStack] = useState<string | null>(null);

  // Stack mutations
  const startStackMutation = useMutation({
    mutationFn: ({ name, type }: { name: string; type: string }) => {
      setLoadingStack(`${type}:${name}`);
      return api.startStack(name, type);
    },
    onSettled: () => {
      setLoadingStack(null);
      queryClient.invalidateQueries({ queryKey: ['containers'] });
    },
  });

  const stopStackMutation = useMutation({
    mutationFn: ({ name, type }: { name: string; type: string }) => {
      setLoadingStack(`${type}:${name}`);
      return api.stopStack(name, type);
    },
    onSettled: () => {
      setLoadingStack(null);
      queryClient.invalidateQueries({ queryKey: ['containers'] });
    },
  });

  const restartStackMutation = useMutation({
    mutationFn: ({ name, type }: { name: string; type: string }) => {
      setLoadingStack(`${type}:${name}`);
      return api.restartStack(name, type);
    },
    onSettled: () => {
      setLoadingStack(null);
      queryClient.invalidateQueries({ queryKey: ['containers'] });
    },
  });

  // Filter containers
  const filteredContainers = useMemo(() => {
    return containers?.filter(container => {
      const mode = container.labels?.mode || container.labels?.config?.mode;
      const hasUpdate = container.labels?.update_available;
      const isRunning = container.state === 'running';

      if (filter === 'running' && !isRunning) return false;
      if (filter === 'stopped' && isRunning) return false;
      if (filter === 'updates' && !hasUpdate) return false;
      if (filter === 'auto' && mode !== 'auto') return false;
      if (filter === 'notify' && mode !== 'notify') return false;

      if (search) {
        const searchLower = search.toLowerCase();
        return (
          container.name.toLowerCase().includes(searchLower) ||
          container.image.toLowerCase().includes(searchLower) ||
          container.host.toLowerCase().includes(searchLower) ||
          container.stack?.name?.toLowerCase().includes(searchLower)
        );
      }

      return true;
    }) || [];
  }, [containers, filter, search]);

  // Group containers by stack
  const stackGroups = useMemo(() => {
    const groups: Map<string, StackGroup> = new Map();
    const standalone: Container[] = [];

    // Create a map of stack name -> managed info
    const managedStacks = new Map<string, { managed: boolean; managedId?: string }>();
    stacks?.forEach(stack => {
      managedStacks.set(stack.name, { managed: stack.managed, managedId: stack.managed_id });
    });

    filteredContainers.forEach(container => {
      if (container.stack?.name) {
        const key = `${container.stack.type}:${container.stack.name}`;
        if (!groups.has(key)) {
          const managedInfo = managedStacks.get(container.stack.name);
          groups.set(key, {
            name: container.stack.name,
            type: container.stack.type,
            containers: [],
            projectDir: container.stack.project_dir,
            managed: managedInfo?.managed,
            managedId: managedInfo?.managedId,
          });
        }
        groups.get(key)!.containers.push(container);
      } else {
        standalone.push(container);
      }
    });

    return { groups: Array.from(groups.values()), standalone };
  }, [filteredContainers, stacks]);

  const toggleStack = (stackName: string) => {
    setExpandedStacks(prev => {
      const next = new Set(prev);
      if (next.has(stackName)) {
        next.delete(stackName);
      } else {
        next.add(stackName);
      }
      return next;
    });
  };

  const toggleSelect = (id: string) => {
    setSelectedContainers(prev =>
      prev.includes(id) ? prev.filter(x => x !== id) : [...prev, id]
    );
  };

  const filterCounts = {
    all: containers?.length || 0,
    running: containers?.filter(c => c.state === 'running')?.length || 0,
    stopped: containers?.filter(c => c.state !== 'running')?.length || 0,
    updates: containers?.filter(c => c.labels?.update_available)?.length || 0,
    auto: containers?.filter(c => (c.labels?.mode || c.labels?.config?.mode) === 'auto')?.length || 0,
    notify: containers?.filter(c => (c.labels?.mode || c.labels?.config?.mode) === 'notify')?.length || 0,
  };

  return (
    <div className="space-y-6 animate-fade-in">
      {/* Header */}
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div>
          <h1 className="text-2xl lg:text-3xl font-bold text-white">Containers</h1>
          <p className="mt-1 text-slate-400">Manage your container update policies</p>
        </div>
        <div className="flex gap-2">
          <Button
            variant={viewMode === 'list' ? 'primary' : 'ghost'}
            size="sm"
            icon={<List className="w-4 h-4" />}
            onClick={() => setViewMode('list')}
          >
            List
          </Button>
          <Button
            variant={viewMode === 'stack' ? 'primary' : 'ghost'}
            size="sm"
            icon={<Layers className="w-4 h-4" />}
            onClick={() => setViewMode('stack')}
          >
            Stacks
          </Button>
          <Button
            onClick={() => refetch()}
            icon={<RefreshCw className="w-4 h-4" />}
            variant="secondary"
          >
            Refresh
          </Button>
        </div>
      </div>

      {/* Filters */}
      <div className="flex flex-col lg:flex-row gap-4">
        <div className="flex-1">
          <Input
            placeholder="Search containers, images, or stacks..."
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            icon={<Search className="w-4 h-4" />}
          />
        </div>
        <div className="flex gap-2 items-center">
          <Button
            variant={showStopped ? 'secondary' : 'ghost'}
            size="sm"
            icon={showStopped ? <Eye className="w-4 h-4" /> : <EyeOff className="w-4 h-4" />}
            onClick={() => setShowStopped(!showStopped)}
          >
            {showStopped ? 'Showing All' : 'Running Only'}
          </Button>
        </div>
      </div>

      {/* Filter Tabs */}
      <div className="flex gap-2 overflow-x-auto pb-2">
        {(['all', 'running', 'stopped', 'updates', 'auto', 'notify'] as FilterType[]).map((f) => (
          <button
            key={f}
            onClick={() => setFilter(f)}
            className={clsx(
              'px-4 py-2.5 rounded-lg font-medium transition-all whitespace-nowrap text-sm',
              filter === f
                ? 'bg-cyan-500 text-white'
                : 'bg-slate-800 text-slate-400 hover:text-white hover:bg-slate-700'
            )}
          >
            {f.charAt(0).toUpperCase() + f.slice(1)}
            {filterCounts[f] > 0 && (
              <span className={clsx(
                'ml-2 px-1.5 py-0.5 rounded text-xs',
                filter === f ? 'bg-white/20' : 'bg-slate-700'
              )}>
                {filterCounts[f]}
              </span>
            )}
          </button>
        ))}
      </div>

      {/* Bulk Actions */}
      {selectedContainers.length > 0 && (
        <Card className="bg-cyan-500/10 border-cyan-500/30">
          <div className="flex items-center justify-between">
            <span className="text-sm text-cyan-400">
              {selectedContainers.length} container{selectedContainers.length > 1 ? 's' : ''} selected
            </span>
            <div className="flex gap-2">
              <Button size="sm" variant="secondary" icon={<Play className="w-4 h-4" />}>
                Start
              </Button>
              <Button size="sm" variant="secondary" icon={<Square className="w-4 h-4" />}>
                Stop
              </Button>
              <Button size="sm" variant="ghost" onClick={() => setSelectedContainers([])}>
                Clear
              </Button>
            </div>
          </div>
        </Card>
      )}

      {/* Content */}
      {isLoading ? (
        <LoadingState />
      ) : viewMode === 'stack' ? (
        <StackView
          groups={stackGroups.groups}
          standalone={stackGroups.standalone}
          expandedStacks={expandedStacks}
          onToggleStack={toggleStack}
          onStart={(id) => startMutation.mutate(id)}
          onStop={(id) => stopMutation.mutate(id)}
          onRestart={(id) => restartMutation.mutate(id)}
          onStartStack={(name, type) => startStackMutation.mutate({ name, type })}
          onStopStack={(name, type) => stopStackMutation.mutate({ name, type })}
          onRestartStack={(name, type) => restartStackMutation.mutate({ name, type })}
          loadingStack={loadingStack}
        />
      ) : (
        <ListView
          containers={filteredContainers}
          selectedContainers={selectedContainers}
          onToggleSelect={toggleSelect}
          onUpdate={(id) => updateMutation.mutate(id)}
          onStart={(id) => startMutation.mutate(id)}
          onStop={(id) => stopMutation.mutate(id)}
          onRestart={(id) => restartMutation.mutate(id)}
          isUpdating={updateMutation.isPending}
        />
      )}
    </div>
  );
}

// Stack View Component
interface StackViewProps {
  groups: StackGroup[];
  standalone: Container[];
  expandedStacks: Set<string>;
  onToggleStack: (name: string) => void;
  onStart: (id: string) => void;
  onStop: (id: string) => void;
  onRestart: (id: string) => void;
  onStartStack: (name: string, type: string) => void;
  onStopStack: (name: string, type: string) => void;
  onRestartStack: (name: string, type: string) => void;
  loadingStack: string | null;
}

function StackView({ groups, standalone, expandedStacks, onToggleStack, onStart, onStop, onRestart, onStartStack, onStopStack, onRestartStack, loadingStack }: StackViewProps) {
  return (
    <div className="space-y-4">
      {/* Stack Groups */}
      {groups.map((group) => {
        const isExpanded = expandedStacks.has(group.name);
        const runningCount = group.containers.filter(c => c.state === 'running').length;
        const allRunning = runningCount === group.containers.length;
        const allStopped = runningCount === 0;
        const isLoading = loadingStack === `${group.type}:${group.name}`;
        
        return (
          <Card key={`${group.type}:${group.name}`} padding="none">
            <div className="flex items-center justify-between p-4 hover:bg-slate-800/50 transition-colors">
              <button
                onClick={() => onToggleStack(group.name)}
                className="flex items-center gap-4 flex-1"
              >
                <div className="w-10 h-10 rounded-lg bg-purple-500/20 flex items-center justify-center">
                  <Folder className="w-5 h-5 text-purple-400" />
                </div>
                <div className="text-left">
                  <div className="flex items-center gap-2">
                    <span className="font-semibold text-white">{group.name}</span>
                    <Badge variant={group.type === 'compose' ? 'info' : 'purple'} size="sm">
                      {group.type}
                    </Badge>
                    {group.managed ? (
                      <Badge variant="success" size="sm">
                        <Shield className="w-3 h-3 mr-1" />
                        Managed
                      </Badge>
                    ) : (
                      <Badge variant="default" size="sm">
                        <ExternalLink className="w-3 h-3 mr-1" />
                        External
                      </Badge>
                    )}
                  </div>
                  <p className="text-sm text-slate-400">
                    {runningCount}/{group.containers.length} running
                    {group.projectDir && ` • ${group.projectDir}`}
                  </p>
                </div>
              </button>
              <div className="flex items-center gap-2">
                {/* Stack Actions */}
                {allStopped ? (
                  <Button
                    size="sm"
                    variant="success"
                    icon={<Play className="w-4 h-4" />}
                    onClick={(e) => {
                      e.stopPropagation();
                      onStartStack(group.name, group.type);
                    }}
                    loading={isLoading}
                  >
                    Start All
                  </Button>
                ) : allRunning ? (
                  <Button
                    size="sm"
                    variant="secondary"
                    icon={<Square className="w-4 h-4" />}
                    onClick={(e) => {
                      e.stopPropagation();
                      onStopStack(group.name, group.type);
                    }}
                    loading={isLoading}
                  >
                    Stop All
                  </Button>
                ) : (
                  <>
                    <Button
                      size="sm"
                      variant="success"
                      icon={<Play className="w-4 h-4" />}
                      onClick={(e) => {
                        e.stopPropagation();
                        onStartStack(group.name, group.type);
                      }}
                      loading={isLoading}
                    >
                      Start All
                    </Button>
                    <Button
                      size="sm"
                      variant="secondary"
                      icon={<Square className="w-4 h-4" />}
                      onClick={(e) => {
                        e.stopPropagation();
                        onStopStack(group.name, group.type);
                      }}
                      loading={isLoading}
                    >
                      Stop All
                    </Button>
                  </>
                )}
                <Button
                  size="sm"
                  variant="ghost"
                  icon={<RotateCcw className="w-4 h-4" />}
                  onClick={(e) => {
                    e.stopPropagation();
                    onRestartStack(group.name, group.type);
                  }}
                  loading={isLoading}
                />
                <Badge variant={allRunning ? 'success' : allStopped ? 'default' : 'warning'}>
                  {allRunning ? 'All Running' : allStopped ? 'Stopped' : 'Partial'}
                </Badge>
                <button onClick={() => onToggleStack(group.name)} className="p-1">
                  {isExpanded ? (
                    <ChevronDown className="w-5 h-5 text-slate-400" />
                  ) : (
                    <ChevronRight className="w-5 h-5 text-slate-400" />
                  )}
                </button>
              </div>
            </div>

            {isExpanded && (
              <div className="border-t border-slate-800">
                {group.containers.map((container) => (
                  <ContainerRow
                    key={container.id}
                    container={container}
                    onStart={onStart}
                    onStop={onStop}
                    onRestart={onRestart}
                    indent
                  />
                ))}
              </div>
            )}
          </Card>
        );
      })}

      {/* Standalone Containers */}
      {standalone.length > 0 && (
        <Card padding="none">
          <div className="p-4 border-b border-slate-800">
            <div className="flex items-center gap-2">
              <ContainerIcon className="w-5 h-5 text-slate-400" />
              <span className="font-semibold text-white">Standalone Containers</span>
              <Badge variant="default" size="sm">{standalone.length}</Badge>
            </div>
          </div>
          {standalone.map((container) => (
            <ContainerRow
              key={container.id}
              container={container}
              onStart={onStart}
              onStop={onStop}
              onRestart={onRestart}
            />
          ))}
        </Card>
      )}

      {groups.length === 0 && standalone.length === 0 && (
        <EmptyState />
      )}
    </div>
  );
}

// List View Component
interface ListViewProps {
  containers: Container[];
  selectedContainers: string[];
  onToggleSelect: (id: string) => void;
  onUpdate: (id: string) => void;
  onStart: (id: string) => void;
  onStop: (id: string) => void;
  onRestart: (id: string) => void;
  isUpdating: boolean;
}

function ListView({ containers, selectedContainers, onToggleSelect, onUpdate, onStart, onStop, onRestart, isUpdating }: ListViewProps) {
  if (containers.length === 0) {
    return <EmptyState />;
  }

  return (
    <Card padding="none">
      <div className="overflow-x-auto">
        <table className="w-full">
          <thead>
            <tr className="border-b border-slate-800">
              <th className="w-12 px-4 py-4">
                <input
                  type="checkbox"
                  checked={selectedContainers.length === containers.length && containers.length > 0}
                  onChange={() => {
                    if (selectedContainers.length === containers.length) {
                      containers.forEach(c => onToggleSelect(c.id));
                    } else {
                      containers.filter(c => !selectedContainers.includes(c.id)).forEach(c => onToggleSelect(c.id));
                    }
                  }}
                  className="rounded border-slate-600 bg-slate-800 text-cyan-500 focus:ring-cyan-500"
                />
              </th>
              <th className="text-left px-6 py-4 text-sm font-medium text-slate-400">Container</th>
              <th className="text-left px-6 py-4 text-sm font-medium text-slate-400">Image</th>
              <th className="text-left px-6 py-4 text-sm font-medium text-slate-400">Stack</th>
              <th className="text-left px-6 py-4 text-sm font-medium text-slate-400">State</th>
              <th className="text-left px-6 py-4 text-sm font-medium text-slate-400">Update</th>
              <th className="text-right px-6 py-4 text-sm font-medium text-slate-400">Actions</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-800">
            {containers.map((container, index) => (
              <tr
                key={container.id}
                className="hover:bg-slate-800/50 transition-colors animate-fade-in"
                style={{ animationDelay: `${index * 20}ms` }}
              >
                <td className="w-12 px-4 py-4">
                  <input
                    type="checkbox"
                    checked={selectedContainers.includes(container.id)}
                    onChange={() => onToggleSelect(container.id)}
                    className="rounded border-slate-600 bg-slate-800 text-cyan-500 focus:ring-cyan-500"
                  />
                </td>
                <td className="px-6 py-4">
                  <Link to={`/containers/${container.id}`} className="flex items-center gap-3 group">
                    <div className={clsx(
                      'w-10 h-10 rounded-lg flex items-center justify-center shrink-0',
                      container.state === 'running' ? 'bg-emerald-500/20' : 'bg-slate-700'
                    )}>
                      <ContainerIcon className={clsx(
                        'w-5 h-5',
                        container.state === 'running' ? 'text-emerald-400' : 'text-slate-400'
                      )} />
                    </div>
                    <div className="min-w-0">
                      <div className="font-medium text-white group-hover:text-cyan-400 transition-colors truncate">
                        {container.name}
                      </div>
                      <div className="text-xs text-slate-500">{container.host}</div>
                    </div>
                  </Link>
                </td>
                <td className="px-6 py-4">
                  <div className="text-sm text-slate-300 font-mono truncate max-w-48">{container.image}</div>
                </td>
                <td className="px-6 py-4">
                  {container.stack ? (
                    <div className="flex items-center gap-2">
                      <Badge variant={container.stack.type === 'compose' ? 'info' : 'purple'} size="sm">
                        {container.stack.name}
                      </Badge>
                    </div>
                  ) : (
                    <span className="text-slate-500 text-sm">—</span>
                  )}
                </td>
                <td className="px-6 py-4">
                  <StatusIndicator
                    status={container.state === 'running' ? 'online' : 'offline'}
                    label={container.state}
                  />
                </td>
                <td className="px-6 py-4">
                  {container.labels?.update_available ? (
                    <Badge variant="warning">
                      <ArrowUpCircle className="w-3.5 h-3.5 mr-1" />
                      Available
                    </Badge>
                  ) : (
                    <Badge variant="success">
                      <CheckCircle className="w-3.5 h-3.5 mr-1" />
                      Up to date
                    </Badge>
                  )}
                </td>
                <td className="px-6 py-4 text-right">
                  <div className="flex justify-end gap-1">
                    {container.state === 'running' ? (
                      <>
                        <Button
                          size="sm"
                          variant="ghost"
                          icon={<Square className="w-4 h-4" />}
                          onClick={() => onStop(container.id)}
                        />
                        <Button
                          size="sm"
                          variant="ghost"
                          icon={<RotateCcw className="w-4 h-4" />}
                          onClick={() => onRestart(container.id)}
                        />
                      </>
                    ) : (
                      <Button
                        size="sm"
                        variant="ghost"
                        icon={<Play className="w-4 h-4 text-emerald-400" />}
                        onClick={() => onStart(container.id)}
                      />
                    )}
                    {container.labels?.update_available && container.state === 'running' && (
                      <Button
                        size="sm"
                        onClick={() => onUpdate(container.id)}
                        loading={isUpdating}
                      >
                        Update
                      </Button>
                    )}
                    <Link to={`/containers/${container.id}`}>
                      <Button size="sm" variant="ghost" icon={<Settings className="w-4 h-4" />} />
                    </Link>
                  </div>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </Card>
  );
}

// Container Row for Stack View
interface ContainerRowProps {
  container: Container;
  onStart: (id: string) => void;
  onStop: (id: string) => void;
  onRestart: (id: string) => void;
  indent?: boolean;
}

function ContainerRow({ container, onStart, onStop, onRestart, indent }: ContainerRowProps) {
  return (
    <div className={clsx(
      'flex items-center justify-between p-4 hover:bg-slate-800/50 transition-colors border-b border-slate-800 last:border-0',
      indent && 'pl-8'
    )}>
      <div className="flex items-center gap-4">
        {indent && <div className="w-4 h-px bg-slate-700" />}
        <div className={clsx(
          'w-8 h-8 rounded flex items-center justify-center shrink-0',
          container.state === 'running' ? 'bg-emerald-500/20' : 'bg-slate-700'
        )}>
          <ContainerIcon className={clsx(
            'w-4 h-4',
            container.state === 'running' ? 'text-emerald-400' : 'text-slate-400'
          )} />
        </div>
        <div>
          <Link
            to={`/containers/${container.id}`}
            className="font-medium text-white hover:text-cyan-400 transition-colors"
          >
            {container.stack?.service || container.name}
          </Link>
          <p className="text-xs text-slate-500">{container.image}</p>
        </div>
      </div>
      <div className="flex items-center gap-2">
        <StatusIndicator
          status={container.state === 'running' ? 'online' : 'offline'}
          size="sm"
        />
        {container.state === 'running' ? (
          <>
            <Button size="sm" variant="ghost" icon={<Square className="w-3.5 h-3.5" />} onClick={() => onStop(container.id)} />
            <Button size="sm" variant="ghost" icon={<RotateCcw className="w-3.5 h-3.5" />} onClick={() => onRestart(container.id)} />
          </>
        ) : (
          <Button size="sm" variant="ghost" icon={<Play className="w-3.5 h-3.5 text-emerald-400" />} onClick={() => onStart(container.id)} />
        )}
        <Link to={`/containers/${container.id}`}>
          <Button size="sm" variant="ghost" icon={<Settings className="w-3.5 h-3.5" />} />
        </Link>
      </div>
    </div>
  );
}

function LoadingState() {
  return (
    <Card padding="none">
      <div className="p-8 text-center text-slate-400">
        <RefreshCw className="w-8 h-8 mx-auto mb-3 animate-spin" />
        Loading containers...
      </div>
    </Card>
  );
}

function EmptyState() {
  return (
    <Card>
      <div className="p-12 text-center">
        <ContainerIcon className="w-12 h-12 mx-auto mb-3 text-slate-600" />
        <p className="text-white font-medium">No containers found</p>
        <p className="text-sm text-slate-500 mt-1">
          Try adjusting your search or filters
        </p>
      </div>
    </Card>
  );
}
