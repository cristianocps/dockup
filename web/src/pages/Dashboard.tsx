import { useQuery } from '@tanstack/react-query';
import { Link } from 'react-router-dom';
import { 
  Container as ContainerIcon, 
  RefreshCw, 
  CheckCircle, 
  Clock,
  ArrowUpCircle,
  TrendingUp,
  AlertTriangle,
  RotateCcw,
  Zap,
  Activity
} from 'lucide-react';
import { api, Container } from '../services/api';
import { Card, CardHeader, CardTitle, CardContent } from '../components/ui/Card';
import { Badge } from '../components/ui/Badge';
import { Button } from '../components/ui/Button';
import { Progress } from '../components/ui/Progress';
import { StatusIndicator } from '../components/ui/StatusIndicator';
import { formatDistanceToNow } from 'date-fns';

export function Dashboard() {
  const { data: containers, isLoading: containersLoading } = useQuery({
    queryKey: ['containers'],
    queryFn: api.getContainers,
    refetchInterval: 30000,
  });

  const { data: stats, isLoading: statsLoading } = useQuery({
    queryKey: ['stats'],
    queryFn: api.getStats,
    refetchInterval: 10000,
  });

  const updatesAvailable = containers?.filter(c => c.labels?.update_available)?.length || 0;
  const autoUpdateEnabled = containers?.filter(c => c.labels?.mode === 'auto')?.length || 0;
  const totalContainers = containers?.length || 0;

  // Calculate success rate
  const totalUpdates = (stats?.successful_updates || 0) + (stats?.failed_updates || 0);
  const successRate = totalUpdates > 0 ? Math.round((stats?.successful_updates || 0) / totalUpdates * 100) : 100;

  return (
    <div className="space-y-6 animate-fade-in">
      {/* Page Header */}
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div>
          <h1 className="text-2xl lg:text-3xl font-bold text-white">Dashboard</h1>
          <p className="mt-1 text-slate-400">Monitor and manage your container updates</p>
        </div>
        <Button
          icon={<RefreshCw className="w-4 h-4" />}
          variant="secondary"
        >
          Scan Now
        </Button>
      </div>

      {/* Stats Grid */}
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
        <StatCard
          title="Total Containers"
          value={totalContainers}
          icon={ContainerIcon}
          color="cyan"
          loading={containersLoading}
          subtitle={`${autoUpdateEnabled} auto-update enabled`}
        />
        <StatCard
          title="Updates Available"
          value={updatesAvailable}
          icon={ArrowUpCircle}
          color="amber"
          loading={containersLoading}
          subtitle={updatesAvailable > 0 ? 'Action needed' : 'All up to date'}
          alert={updatesAvailable > 0}
        />
        <StatCard
          title="Success Rate"
          value={`${successRate}%`}
          icon={TrendingUp}
          color="emerald"
          loading={statsLoading}
          subtitle={`${stats?.successful_updates || 0} successful updates`}
        />
        <StatCard
          title="Queue Status"
          value={stats?.queued_items || 0}
          icon={Clock}
          color="purple"
          loading={statsLoading}
          subtitle="Pending updates"
        />
      </div>

      {/* Main Content Grid */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        {/* Containers with Updates - Larger Card */}
        <div className="lg:col-span-2">
          <Card>
            <CardHeader>
              <CardTitle className="flex items-center gap-2">
                <ArrowUpCircle className="w-5 h-5 text-amber-400" />
                Containers with Updates
              </CardTitle>
              {updatesAvailable > 0 && (
                <Badge variant="warning">{updatesAvailable} available</Badge>
              )}
            </CardHeader>
            <CardContent>
              {containersLoading ? (
                <LoadingState />
              ) : updatesAvailable === 0 ? (
                <EmptyState
                  icon={CheckCircle}
                  title="All containers are up to date!"
                  description="No pending updates at this time."
                  color="emerald"
                />
              ) : (
                <div className="space-y-3">
                  {containers?.filter(c => c.labels?.update_available).slice(0, 5).map((container, index) => (
                    <ContainerUpdateCard
                      key={container.id}
                      container={container}
                      index={index}
                    />
                  ))}
                  {updatesAvailable > 5 && (
                    <Link
                      to="/updates"
                      className="block text-center py-3 text-sm text-cyan-400 hover:text-cyan-300 transition-colors"
                    >
                      View all {updatesAvailable} updates →
                    </Link>
                  )}
                </div>
              )}
            </CardContent>
          </Card>
        </div>

        {/* Live Activity Feed */}
        <div className="lg:col-span-1">
          <Card>
            <CardHeader>
              <CardTitle className="flex items-center gap-2">
                <Activity className="w-5 h-5 text-cyan-400" />
                Live Activity
              </CardTitle>
              <StatusIndicator status="online" size="sm" />
            </CardHeader>
            <CardContent>
              <ActivityFeed />
            </CardContent>
          </Card>
        </div>
      </div>

      {/* Bottom Stats Row */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        {/* Update Summary */}
        <Card>
          <CardHeader>
            <CardTitle>Update Summary (24h)</CardTitle>
          </CardHeader>
          <CardContent>
            <div className="space-y-4">
              <SummaryRow
                label="Successful Updates"
                value={stats?.successful_updates || 0}
                icon={CheckCircle}
                color="emerald"
              />
              <SummaryRow
                label="Failed Updates"
                value={stats?.failed_updates || 0}
                icon={AlertTriangle}
                color="red"
              />
              <SummaryRow
                label="Rollbacks"
                value={stats?.rolled_back_updates || 0}
                icon={RotateCcw}
                color="amber"
              />
              
              <div className="pt-4 border-t border-slate-800">
                <div className="flex justify-between text-sm mb-2">
                  <span className="text-slate-400">Overall Health</span>
                  <span className="text-white font-medium">{successRate}%</span>
                </div>
                <Progress value={successRate} variant={successRate >= 90 ? 'success' : successRate >= 70 ? 'warning' : 'danger'} />
              </div>
            </div>
          </CardContent>
        </Card>

        {/* Container Health Grid */}
        <Card>
          <CardHeader>
            <CardTitle>Container Health</CardTitle>
            <Link to="/containers" className="text-sm text-cyan-400 hover:text-cyan-300">
              View all →
            </Link>
          </CardHeader>
          <CardContent>
            <ContainerHealthGrid containers={containers || []} loading={containersLoading} />
          </CardContent>
        </Card>
      </div>
    </div>
  );
}

// Stat Card Component
interface StatCardProps {
  title: string;
  value: string | number;
  icon: React.ComponentType<{ className?: string }>;
  color: 'cyan' | 'amber' | 'emerald' | 'purple' | 'red';
  loading?: boolean;
  subtitle?: string;
  alert?: boolean;
}

function StatCard({ title, value, icon: Icon, color, loading, subtitle, alert }: StatCardProps) {
  const colorClasses = {
    cyan: 'bg-cyan-500/10 text-cyan-400 border-cyan-500/20',
    amber: 'bg-amber-500/10 text-amber-400 border-amber-500/20',
    emerald: 'bg-emerald-500/10 text-emerald-400 border-emerald-500/20',
    purple: 'bg-purple-500/10 text-purple-400 border-purple-500/20',
    red: 'bg-red-500/10 text-red-400 border-red-500/20',
  };

  const iconColors = {
    cyan: 'text-cyan-400',
    amber: 'text-amber-400',
    emerald: 'text-emerald-400',
    purple: 'text-purple-400',
    red: 'text-red-400',
  };

  return (
    <Card className={`relative overflow-hidden ${alert ? 'border-amber-500/50' : ''}`}>
      {alert && (
        <div className="absolute top-0 right-0 w-20 h-20 bg-amber-500/10 rounded-full -translate-y-1/2 translate-x-1/2" />
      )}
      <div className="flex items-start gap-4 relative">
        <div className={`p-3 rounded-xl border ${colorClasses[color]}`}>
          <Icon className={`w-6 h-6 ${iconColors[color]}`} />
        </div>
        <div className="flex-1 min-w-0">
          <p className="text-sm font-medium text-slate-400">{title}</p>
          {loading ? (
            <div className="h-8 w-20 bg-slate-800 rounded animate-pulse mt-1" />
          ) : (
            <p className="text-2xl font-bold text-white mt-0.5">{value}</p>
          )}
          {subtitle && (
            <p className="text-xs text-slate-500 mt-1 truncate">{subtitle}</p>
          )}
        </div>
      </div>
    </Card>
  );
}

// Container Update Card
interface ContainerUpdateCardContainerType {
  id: string;
  name: string;
  image: string;
  host: string;
  labels?: { mode?: string };
}

interface ContainerUpdateCardProps {
  container: ContainerUpdateCardContainerType;
  index: number;
}

function ContainerUpdateCard({ container, index }: ContainerUpdateCardProps) {
  return (
    <div
      className="flex items-center justify-between p-4 bg-slate-800/50 rounded-lg border border-slate-700/50 hover:border-slate-600 transition-all animate-slide-in-up"
      style={{ animationDelay: `${index * 50}ms` }}
    >
      <div className="flex items-center gap-4 min-w-0">
        <div className="w-10 h-10 rounded-lg bg-amber-500/20 flex items-center justify-center shrink-0">
          <ArrowUpCircle className="w-5 h-5 text-amber-400" />
        </div>
        <div className="min-w-0">
          <Link
            to={`/containers/${container.id}`}
            className="font-medium text-white hover:text-cyan-400 transition-colors block truncate"
          >
            {container.name}
          </Link>
          <p className="text-sm text-slate-400 truncate">{container.image}</p>
        </div>
      </div>
      <div className="flex items-center gap-3 shrink-0 ml-4">
        <Badge variant={container.labels?.mode === 'auto' ? 'success' : 'info'} size="sm">
          {container.labels?.mode || 'notify'}
        </Badge>
        <Button size="sm">
          <Zap className="w-3.5 h-3.5" />
          Update
        </Button>
      </div>
    </div>
  );
}

// Activity Feed
function ActivityFeed() {
  // Mock activity data - in real implementation, this would come from WebSocket or polling
  const activities = [
    { id: '1', type: 'scan', message: 'Scan completed', time: new Date(Date.now() - 5 * 60 * 1000), status: 'success' },
    { id: '2', type: 'update', message: 'nginx updated to 1.25.4', time: new Date(Date.now() - 15 * 60 * 1000), status: 'success' },
    { id: '3', type: 'queue', message: 'postgres queued for update', time: new Date(Date.now() - 30 * 60 * 1000), status: 'pending' },
    { id: '4', type: 'error', message: 'redis update failed', time: new Date(Date.now() - 45 * 60 * 1000), status: 'failed' },
    { id: '5', type: 'rollback', message: 'redis rolled back', time: new Date(Date.now() - 50 * 60 * 1000), status: 'warning' },
  ];

  const statusColors = {
    success: 'bg-emerald-400',
    pending: 'bg-amber-400',
    failed: 'bg-red-400',
    warning: 'bg-amber-400',
  };

  return (
    <div className="space-y-3">
      {activities.map((activity, index) => (
        <div
          key={activity.id}
          className="flex items-start gap-3 animate-slide-in-up"
          style={{ animationDelay: `${index * 50}ms` }}
        >
          <div className="relative mt-1">
            <div className={`w-2 h-2 rounded-full ${statusColors[activity.status as keyof typeof statusColors]}`} />
            {index < activities.length - 1 && (
              <div className="absolute top-3 left-1/2 -translate-x-1/2 w-px h-8 bg-slate-700" />
            )}
          </div>
          <div className="flex-1 min-w-0">
            <p className="text-sm text-slate-300 truncate">{activity.message}</p>
            <p className="text-xs text-slate-500">
              {formatDistanceToNow(activity.time, { addSuffix: true })}
            </p>
          </div>
        </div>
      ))}
      <Link
        to="/logs"
        className="block text-center py-2 text-sm text-cyan-400 hover:text-cyan-300 transition-colors"
      >
        View full activity →
      </Link>
    </div>
  );
}

// Summary Row
interface SummaryRowProps {
  label: string;
  value: number;
  icon: React.ComponentType<{ className?: string }>;
  color: 'emerald' | 'red' | 'amber';
}

function SummaryRow({ label, value, icon: Icon, color }: SummaryRowProps) {
  const colors = {
    emerald: 'text-emerald-400',
    red: 'text-red-400',
    amber: 'text-amber-400',
  };

  return (
    <div className="flex items-center justify-between">
      <div className="flex items-center gap-3">
        <Icon className={`w-5 h-5 ${colors[color]}`} />
        <span className="text-slate-400">{label}</span>
      </div>
      <span className={`font-semibold ${colors[color]}`}>{value}</span>
    </div>
  );
}

// Container Health Grid
interface ContainerHealthGridProps {
  containers: Container[];
  loading: boolean;
}

function ContainerHealthGrid({ containers, loading }: ContainerHealthGridProps) {
  if (loading) {
    return (
      <div className="grid grid-cols-8 gap-1.5">
        {Array.from({ length: 24 }).map((_, i) => (
          <div key={i} className="aspect-square rounded bg-slate-800 animate-pulse" />
        ))}
      </div>
    );
  }

  if (containers.length === 0) {
    return (
      <EmptyState
        icon={ContainerIcon}
        title="No containers"
        description="No containers are being monitored."
        color="slate"
      />
    );
  }

  return (
    <div className="grid grid-cols-8 gap-1.5">
      {containers.slice(0, 24).map((container) => {
        const hasUpdate = container.labels?.update_available;
        let color = 'bg-emerald-500/60 hover:bg-emerald-500';
        if (hasUpdate) color = 'bg-amber-500/60 hover:bg-amber-500';
        if (container.status !== 'running') color = 'bg-slate-600 hover:bg-slate-500';

        return (
          <Link
            key={container.id}
            to={`/containers/${container.id}`}
            className={`aspect-square rounded ${color} transition-colors cursor-pointer`}
            title={`${container.name} - ${hasUpdate ? 'Update available' : 'Up to date'}`}
          />
        );
      })}
      {containers.length > 24 && (
        <div className="col-span-8 text-center text-xs text-slate-500 mt-2">
          +{containers.length - 24} more containers
        </div>
      )}
    </div>
  );
}

// Loading State
function LoadingState() {
  return (
    <div className="space-y-3">
      {[1, 2, 3].map((i) => (
        <div key={i} className="flex items-center gap-4 p-4 bg-slate-800/50 rounded-lg animate-pulse">
          <div className="w-10 h-10 rounded-lg bg-slate-700" />
          <div className="flex-1 space-y-2">
            <div className="h-4 bg-slate-700 rounded w-1/3" />
            <div className="h-3 bg-slate-700 rounded w-1/2" />
          </div>
        </div>
      ))}
    </div>
  );
}

// Empty State
interface EmptyStateProps {
  icon: React.ComponentType<{ className?: string }>;
  title: string;
  description: string;
  color: 'emerald' | 'slate' | 'amber';
}

function EmptyState({ icon: Icon, title, description, color }: EmptyStateProps) {
  const colors = {
    emerald: 'text-emerald-400',
    slate: 'text-slate-400',
    amber: 'text-amber-400',
  };

  return (
    <div className="text-center py-8">
      <Icon className={`w-12 h-12 mx-auto mb-3 ${colors[color]} opacity-60`} />
      <p className="text-white font-medium">{title}</p>
      <p className="text-sm text-slate-500 mt-1">{description}</p>
    </div>
  );
}
