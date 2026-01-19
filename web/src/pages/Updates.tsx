import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Link } from 'react-router-dom';
import { 
  RefreshCw, 
  Clock, 
  CheckCircle, 
  ArrowUpCircle,
  Play,
  Pause,
  Filter
} from 'lucide-react';
import { api } from '../services/api';
import { Card, CardHeader, CardTitle, CardContent } from '../components/ui/Card';
import { Button } from '../components/ui/Button';
import { Badge } from '../components/ui/Badge';
import { Tabs, TabsList, TabsTrigger, TabsContent } from '../components/ui/Tabs';
import { Progress } from '../components/ui/Progress';
import { formatDistanceToNow } from 'date-fns';

export function Updates() {
  const [activeTab, setActiveTab] = useState('queue');

  const { data: queue, isLoading: queueLoading } = useQuery({
    queryKey: ['updateQueue'],
    queryFn: api.getUpdateQueue,
    refetchInterval: 5000,
  });

  const { data: history, isLoading: historyLoading } = useQuery({
    queryKey: ['updateHistory'],
    queryFn: api.getUpdateHistory,
  });

  const queuedCount = queue?.filter(u => u.status === 'pending').length || 0;
  const inProgressCount = queue?.filter(u => u.type === 'update_started').length || 0;

  return (
    <div className="space-y-6 animate-fade-in">
      {/* Header */}
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div>
          <h1 className="text-2xl lg:text-3xl font-bold text-white">Updates</h1>
          <p className="mt-1 text-slate-400">Manage update queue and view history</p>
        </div>
        <div className="flex gap-3">
          <Button variant="secondary" icon={<Pause className="w-4 h-4" />}>
            Pause Queue
          </Button>
          <Button icon={<Play className="w-4 h-4" />}>
            Process All
          </Button>
        </div>
      </div>

      {/* Tabs */}
      <Tabs value={activeTab} onValueChange={setActiveTab}>
        <TabsList>
          <TabsTrigger value="queue">
            Queue
            {queuedCount > 0 && (
              <Badge variant="warning" size="sm" className="ml-2">{queuedCount}</Badge>
            )}
          </TabsTrigger>
          <TabsTrigger value="in-progress">
            In Progress
            {inProgressCount > 0 && (
              <Badge variant="info" size="sm" className="ml-2">{inProgressCount}</Badge>
            )}
          </TabsTrigger>
          <TabsTrigger value="history">History</TabsTrigger>
        </TabsList>

        <TabsContent value="queue">
          <QueueView queue={queue || []} loading={queueLoading} />
        </TabsContent>

        <TabsContent value="in-progress">
          <InProgressView />
        </TabsContent>

        <TabsContent value="history">
          <HistoryView history={history || []} loading={historyLoading} />
        </TabsContent>
      </Tabs>
    </div>
  );
}

function QueueView({ queue, loading }: { queue: any[]; loading: boolean }) {
  const waitingForWindow = queue.filter(u => u.type === 'update_queued');
  const readyNow = queue.filter(u => u.status === 'pending' && u.type !== 'update_queued');

  if (loading) {
    return <LoadingSkeleton />;
  }

  if (queue.length === 0) {
    return (
      <Card>
        <div className="py-12 text-center">
          <CheckCircle className="w-12 h-12 mx-auto mb-3 text-emerald-400 opacity-60" />
          <p className="text-white font-medium">Queue is empty</p>
          <p className="text-sm text-slate-500 mt-1">No pending updates at this time.</p>
        </div>
      </Card>
    );
  }

  return (
    <div className="space-y-6">
      {/* Waiting for Window */}
      {waitingForWindow.length > 0 && (
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <Clock className="w-5 h-5 text-amber-400" />
              Waiting for Window ({waitingForWindow.length})
            </CardTitle>
          </CardHeader>
          <CardContent>
            <div className="space-y-3">
              {waitingForWindow.map((update) => (
                <QueueItem key={update.id} update={update} type="waiting" />
              ))}
            </div>
          </CardContent>
        </Card>
      )}

      {/* Ready Now */}
      {readyNow.length > 0 && (
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <ArrowUpCircle className="w-5 h-5 text-cyan-400" />
              Ready Now ({readyNow.length})
            </CardTitle>
          </CardHeader>
          <CardContent>
            <div className="space-y-3">
              {readyNow.map((update) => (
                <QueueItem key={update.id} update={update} type="ready" />
              ))}
            </div>
          </CardContent>
        </Card>
      )}
    </div>
  );
}

function QueueItem({ update, type }: { update: any; type: 'waiting' | 'ready' }) {
  return (
    <div className="flex items-center justify-between p-4 bg-slate-800/50 rounded-lg border border-slate-700/50">
      <div className="flex items-center gap-4">
        <div className={`w-10 h-10 rounded-lg flex items-center justify-center ${
          type === 'waiting' ? 'bg-amber-500/20' : 'bg-cyan-500/20'
        }`}>
          {type === 'waiting' ? (
            <Clock className="w-5 h-5 text-amber-400" />
          ) : (
            <ArrowUpCircle className="w-5 h-5 text-cyan-400" />
          )}
        </div>
        <div>
          <p className="font-medium text-white">{update.container?.name || 'Unknown'}</p>
          <p className="text-sm text-slate-400">{update.image?.current} → {update.image?.new}</p>
        </div>
      </div>
      <div className="flex items-center gap-3">
        {type === 'waiting' && (
          <span className="text-xs text-slate-500">Window: 02:00-04:00</span>
        )}
        <Button size="sm" variant={type === 'ready' ? 'primary' : 'secondary'}>
          {type === 'waiting' ? 'Force Now' : 'Update'}
        </Button>
      </div>
    </div>
  );
}

function InProgressView() {
  // Mock in-progress update
  const inProgress = {
    container: 'nginx-proxy',
    currentStep: 'health-check',
    steps: [
      { name: 'Pre-update hook', status: 'completed' },
      { name: 'Pull new image', status: 'completed' },
      { name: 'Stop container', status: 'completed' },
      { name: 'Create new container', status: 'completed' },
      { name: 'Health check', status: 'in_progress', progress: 65 },
      { name: 'Post-update hook', status: 'pending' },
    ],
  };

  return (
    <Card>
      <CardHeader>
        <CardTitle className="flex items-center gap-2">
          <RefreshCw className="w-5 h-5 text-cyan-400 animate-spin" />
          Updating: {inProgress.container}
        </CardTitle>
        <Button size="sm" variant="danger">Cancel</Button>
      </CardHeader>
      <CardContent>
        <div className="space-y-4">
          {inProgress.steps.map((step, index) => (
            <div key={index} className="flex items-center gap-4">
              <div className="w-6 h-6 flex items-center justify-center">
                {step.status === 'completed' && (
                  <CheckCircle className="w-5 h-5 text-emerald-400" />
                )}
                {step.status === 'in_progress' && (
                  <RefreshCw className="w-5 h-5 text-cyan-400 animate-spin" />
                )}
                {step.status === 'pending' && (
                  <div className="w-3 h-3 rounded-full bg-slate-600" />
                )}
              </div>
              <div className="flex-1">
                <div className="flex items-center justify-between mb-1">
                  <span className={`text-sm ${step.status === 'pending' ? 'text-slate-500' : 'text-white'}`}>
                    {step.name}
                  </span>
                  {step.status === 'in_progress' && (
                    <span className="text-xs text-cyan-400">{step.progress}%</span>
                  )}
                </div>
                {step.status === 'in_progress' && (
                  <Progress value={step.progress || 0} size="sm" animated />
                )}
              </div>
            </div>
          ))}
        </div>
      </CardContent>
    </Card>
  );
}

function HistoryView({ history, loading }: { history: any[]; loading: boolean }) {
  if (loading) {
    return <LoadingSkeleton />;
  }

  return (
    <Card padding="none">
      <div className="px-6 py-4 border-b border-slate-800 flex items-center justify-between">
        <div className="flex items-center gap-4">
          <Button size="sm" variant="ghost" icon={<Filter className="w-4 h-4" />}>
            Filter
          </Button>
        </div>
        <Button size="sm" variant="ghost">Export</Button>
      </div>
      <div className="overflow-x-auto">
        <table className="w-full">
          <thead>
            <tr className="border-b border-slate-800">
              <th className="text-left px-6 py-4 text-sm font-medium text-slate-400">Container</th>
              <th className="text-left px-6 py-4 text-sm font-medium text-slate-400">Update</th>
              <th className="text-left px-6 py-4 text-sm font-medium text-slate-400">Status</th>
              <th className="text-left px-6 py-4 text-sm font-medium text-slate-400">Duration</th>
              <th className="text-left px-6 py-4 text-sm font-medium text-slate-400">Time</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-800">
            {history.length === 0 ? (
              <tr>
                <td colSpan={5} className="px-6 py-12 text-center text-slate-400">
                  No update history yet
                </td>
              </tr>
            ) : (
              history.map((item) => (
                <tr key={item.id} className="hover:bg-slate-800/50 transition-colors">
                  <td className="px-6 py-4">
                    <Link to={`/containers/${item.container_id}`} className="text-white hover:text-cyan-400">
                      {item.container_name}
                    </Link>
                  </td>
                  <td className="px-6 py-4 text-sm text-slate-400">
                    {item.old_image} → {item.new_image}
                  </td>
                  <td className="px-6 py-4">
                    <Badge
                      variant={
                        item.status === 'completed' ? 'success' :
                        item.status === 'failed' ? 'danger' : 'warning'
                      }
                    >
                      {item.status}
                    </Badge>
                  </td>
                  <td className="px-6 py-4 text-sm text-slate-400">
                    {Math.round(item.duration_ms / 1000)}s
                  </td>
                  <td className="px-6 py-4 text-sm text-slate-400">
                    {formatDistanceToNow(new Date(item.completed_at), { addSuffix: true })}
                  </td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>
    </Card>
  );
}

function LoadingSkeleton() {
  return (
    <Card>
      <div className="space-y-4">
        {[1, 2, 3].map((i) => (
          <div key={i} className="h-16 bg-slate-800 rounded-lg animate-pulse" />
        ))}
      </div>
    </Card>
  );
}
