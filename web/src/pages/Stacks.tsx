import { useState, useEffect } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { Link, useNavigate } from 'react-router-dom';
import { 
  Layers, 
  Plus, 
  Play, 
  Square, 
  Edit,
  Trash2,
  Rocket,
  ExternalLink,
  Shield,
  CheckCircle,
  Clock,
  XCircle,
  FileCode
} from 'lucide-react';
import { api, Stack, ManagedStack } from '../services/api';
import { Card } from '../components/ui/Card';
import { Button } from '../components/ui/Button';
import { Badge } from '../components/ui/Badge';
import clsx from 'clsx';

export function Stacks() {
  const [activeTab, setActiveTab] = useState<'all' | 'managed'>('all');
  const [deployingStackId, setDeployingStackId] = useState<string | null>(null);
  const navigate = useNavigate();
  const queryClient = useQueryClient();

  // Fetch all stacks (running containers grouped by stack)
  const { data: stacks, isLoading: stacksLoading } = useQuery({
    queryKey: ['stacks'],
    queryFn: api.getStacks,
    refetchInterval: 30000,
  });

  // Check if any stack is in deploying state
  const hasDeployingStack = deployingStackId !== null;

  // Fetch managed stacks - poll frequently when deploying
  const { data: managedStacks, isLoading: managedLoading } = useQuery({
    queryKey: ['managedStacks'],
    queryFn: api.getManagedStacks,
    refetchInterval: hasDeployingStack ? 1500 : 10000,
    staleTime: hasDeployingStack ? 0 : 5000,
  });

  // Clear deploying state when status changes from "deploying"
  useEffect(() => {
    if (deployingStackId && managedStacks) {
      const deployingStack = managedStacks.find(s => s.id === deployingStackId);
      if (deployingStack && deployingStack.status !== 'deploying') {
        setDeployingStackId(null);
      }
    }
  }, [deployingStackId, managedStacks]);

  // Mutations
  const startStackMutation = useMutation({
    mutationFn: ({ name, type }: { name: string; type: string }) => api.startStack(name, type),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['stacks'] }),
  });

  const stopStackMutation = useMutation({
    mutationFn: ({ name, type }: { name: string; type: string }) => api.stopStack(name, type),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['stacks'] }),
  });

  const deployMutation = useMutation({
    mutationFn: (id: string) => api.deployManagedStack(id),
    onMutate: (id) => {
      setDeployingStackId(id);
    },
    onSuccess: () => {
      // Immediately refetch to get updated status
      queryClient.invalidateQueries({ queryKey: ['stacks'] });
      queryClient.invalidateQueries({ queryKey: ['managedStacks'] });
    },
    onError: () => {
      setDeployingStackId(null);
    },
  });

  const deleteMutation = useMutation({
    mutationFn: (id: string) => api.deleteManagedStack(id, true),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['managedStacks'] });
    },
  });

  return (
    <div className="space-y-6 animate-fade-in">
      {/* Header */}
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div>
          <h1 className="text-2xl lg:text-3xl font-bold text-white">Stacks</h1>
          <p className="mt-1 text-slate-400">Manage Docker Compose stacks and deployments</p>
        </div>
        <Button
          icon={<Plus className="w-4 h-4" />}
          onClick={() => navigate('/stacks/new')}
        >
          Create Stack
        </Button>
      </div>

      {/* Tabs */}
      <div className="flex gap-2">
        <button
          onClick={() => setActiveTab('all')}
          className={clsx(
            'px-4 py-2.5 rounded-lg font-medium transition-all text-sm',
            activeTab === 'all'
              ? 'bg-cyan-500 text-white'
              : 'bg-slate-800 text-slate-400 hover:text-white hover:bg-slate-700'
          )}
        >
          All Stacks
          <span className={clsx(
            'ml-2 px-1.5 py-0.5 rounded text-xs',
            activeTab === 'all' ? 'bg-white/20' : 'bg-slate-700'
          )}>
            {stacks?.length || 0}
          </span>
        </button>
        <button
          onClick={() => setActiveTab('managed')}
          className={clsx(
            'px-4 py-2.5 rounded-lg font-medium transition-all text-sm',
            activeTab === 'managed'
              ? 'bg-cyan-500 text-white'
              : 'bg-slate-800 text-slate-400 hover:text-white hover:bg-slate-700'
          )}
        >
          Managed by Dockup
          <span className={clsx(
            'ml-2 px-1.5 py-0.5 rounded text-xs',
            activeTab === 'managed' ? 'bg-white/20' : 'bg-slate-700'
          )}>
            {managedStacks?.length || 0}
          </span>
        </button>
      </div>

      {/* Content */}
      {activeTab === 'all' ? (
        <AllStacksView
          stacks={stacks || []}
          loading={stacksLoading}
          onStart={(name, type) => startStackMutation.mutate({ name, type })}
          onStop={(name, type) => stopStackMutation.mutate({ name, type })}
          isLoading={startStackMutation.isPending || stopStackMutation.isPending}
        />
      ) : (
        <ManagedStacksView
          stacks={managedStacks || []}
          loading={managedLoading}
          onDeploy={(id) => deployMutation.mutate(id)}
          onDelete={(id) => deleteMutation.mutate(id)}
          deployingStackId={deployingStackId}
        />
      )}
    </div>
  );
}

// All Stacks View
interface AllStacksViewProps {
  stacks: Stack[];
  loading: boolean;
  onStart: (name: string, type: string) => void;
  onStop: (name: string, type: string) => void;
  isLoading: boolean;
}

function AllStacksView({ stacks, loading, onStart, onStop, isLoading }: AllStacksViewProps) {
  const navigate = useNavigate();

  if (loading) {
    return <LoadingSkeleton />;
  }

  if (stacks.length === 0) {
    return (
      <Card>
        <div className="py-12 text-center">
          <Layers className="w-12 h-12 mx-auto mb-3 text-slate-600" />
          <p className="text-white font-medium">No stacks found</p>
          <p className="text-sm text-slate-500 mt-1">
            Deploy a Docker Compose stack to see it here
          </p>
        </div>
      </Card>
    );
  }

  return (
    <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
      {stacks.map((stack) => {
        const allRunning = stack.running === stack.containers;
        const allStopped = stack.running === 0;

        return (
          <Card key={`${stack.type}:${stack.name}`} className="group hover:border-slate-700 transition-colors">
            <div className="flex items-start justify-between mb-4">
              <div className="flex items-center gap-3">
                <div className={clsx(
                  'w-10 h-10 rounded-lg flex items-center justify-center',
                  allRunning ? 'bg-emerald-500/20' : allStopped ? 'bg-slate-700' : 'bg-amber-500/20'
                )}>
                  <Layers className={clsx(
                    'w-5 h-5',
                    allRunning ? 'text-emerald-400' : allStopped ? 'text-slate-400' : 'text-amber-400'
                  )} />
                </div>
                <div>
                  <h3 className="font-semibold text-white">{stack.name}</h3>
                  <div className="flex items-center gap-2 mt-1">
                    <Badge variant={stack.type === 'compose' ? 'info' : 'purple'} size="sm">
                      {stack.type}
                    </Badge>
                    {stack.managed ? (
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
                </div>
              </div>
            </div>

            <div className="space-y-3 mb-4">
              <div className="flex justify-between text-sm">
                <span className="text-slate-400">Services</span>
                <span className="text-white">{stack.services.length}</span>
              </div>
              <div className="flex justify-between text-sm">
                <span className="text-slate-400">Containers</span>
                <span className="text-white">{stack.running}/{stack.containers} running</span>
              </div>
              {stack.project_dir && (
                <div className="text-xs text-slate-500 font-mono truncate">
                  {stack.project_dir}
                </div>
              )}
            </div>

            <div className="flex gap-2">
              {allStopped ? (
                <Button
                  size="sm"
                  variant="success"
                  icon={<Play className="w-4 h-4" />}
                  onClick={() => onStart(stack.name, stack.type)}
                  loading={isLoading}
                  className="flex-1"
                >
                  Start
                </Button>
              ) : (
                <Button
                  size="sm"
                  variant="secondary"
                  icon={<Square className="w-4 h-4" />}
                  onClick={() => onStop(stack.name, stack.type)}
                  loading={isLoading}
                  className="flex-1"
                >
                  Stop
                </Button>
              )}
              {stack.managed && stack.managed_id && (
                <Button
                  size="sm"
                  variant="ghost"
                  icon={<Edit className="w-4 h-4" />}
                  onClick={() => navigate(`/stacks/${stack.managed_id}`)}
                />
              )}
            </div>
          </Card>
        );
      })}
    </div>
  );
}

// Managed Stacks View
interface ManagedStacksViewProps {
  stacks: ManagedStack[];
  loading: boolean;
  onDeploy: (id: string) => void;
  onDelete: (id: string) => void;
  deployingStackId: string | null;
}

function ManagedStacksView({ stacks, loading, onDeploy, onDelete, deployingStackId }: ManagedStacksViewProps) {
  const navigate = useNavigate();

  if (loading) {
    return <LoadingSkeleton />;
  }

  if (stacks.length === 0) {
    return (
      <Card>
        <div className="py-12 text-center">
          <Shield className="w-12 h-12 mx-auto mb-3 text-slate-600" />
          <p className="text-white font-medium">No managed stacks</p>
          <p className="text-sm text-slate-500 mt-1">
            Create a stack to manage it through Dockup
          </p>
          <Button
            className="mt-4"
            icon={<Plus className="w-4 h-4" />}
            onClick={() => navigate('/stacks/new')}
          >
            Create Stack
          </Button>
        </div>
      </Card>
    );
  }

  return (
    <div className="space-y-4">
      {stacks.map((stack) => {
        const statusInfo = getStatusInfo(stack.status);
        const StatusIcon = statusInfo.icon;

        return (
          <Card key={stack.id} padding="none" className="hover:border-slate-700 transition-colors">
            <div className="p-4 flex items-center justify-between">
              <div className="flex items-center gap-4">
                <div className="w-12 h-12 rounded-lg bg-purple-500/20 flex items-center justify-center">
                  <FileCode className="w-6 h-6 text-purple-400" />
                </div>
                <div>
                  <div className="flex items-center gap-2">
                    <Link
                      to={`/stacks/${stack.id}`}
                      className="font-semibold text-white hover:text-cyan-400 transition-colors"
                    >
                      {stack.name}
                    </Link>
                    <Badge 
                      variant={statusInfo.color as 'success' | 'warning' | 'danger' | 'default' | 'info'}
                      size="sm"
                    >
                      <StatusIcon className="w-3 h-3 mr-1" />
                      {statusInfo.label}
                    </Badge>
                  </div>
                  {stack.description && (
                    <p className="text-sm text-slate-400 mt-0.5">{stack.description}</p>
                  )}
                  <div className="flex items-center gap-3 mt-1 text-xs text-slate-500">
                    <span>Version {stack.version}</span>
                    {stack.last_deployed && (
                      <span>Last deployed: {new Date(stack.last_deployed).toLocaleDateString()}</span>
                    )}
                  </div>
                </div>
              </div>
              <div className="flex items-center gap-2">
                <Button
                  size="sm"
                  variant="secondary"
                  icon={<Edit className="w-4 h-4" />}
                  onClick={() => navigate(`/stacks/${stack.id}`)}
                >
                  Edit
                </Button>
                <Button
                  size="sm"
                  icon={<Rocket className="w-4 h-4" />}
                  onClick={() => onDeploy(stack.id)}
                  loading={deployingStackId === stack.id || stack.status === 'deploying'}
                  disabled={deployingStackId === stack.id || stack.status === 'deploying'}
                >
                  {stack.status === 'deploying' ? 'Deploying...' : 'Deploy'}
                </Button>
                <Button
                  size="sm"
                  variant="ghost"
                  icon={<Trash2 className="w-4 h-4 text-red-400" />}
                  onClick={() => {
                    if (confirm('Are you sure you want to delete this stack?')) {
                      onDelete(stack.id);
                    }
                  }}
                />
              </div>
            </div>
          </Card>
        );
      })}
    </div>
  );
}

function getStatusInfo(status: string) {
  switch (status) {
    case 'deployed':
      return { icon: CheckCircle, color: 'success', label: 'Deployed' };
    case 'deploying':
      return { icon: Rocket, color: 'info', label: 'Deploying' };
    case 'stopped':
      return { icon: Square, color: 'default', label: 'Stopped' };
    case 'error':
      return { icon: XCircle, color: 'danger', label: 'Error' };
    case 'pending':
    default:
      return { icon: Clock, color: 'warning', label: 'Pending' };
  }
}

function LoadingSkeleton() {
  return (
    <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
      {[1, 2, 3].map((i) => (
        <Card key={i}>
          <div className="animate-pulse space-y-4">
            <div className="flex items-center gap-3">
              <div className="w-10 h-10 rounded-lg bg-slate-700" />
              <div className="space-y-2">
                <div className="h-4 bg-slate-700 rounded w-24" />
                <div className="h-3 bg-slate-700 rounded w-16" />
              </div>
            </div>
            <div className="space-y-2">
              <div className="h-3 bg-slate-700 rounded w-full" />
              <div className="h-3 bg-slate-700 rounded w-2/3" />
            </div>
          </div>
        </Card>
      ))}
    </div>
  );
}
