import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Link } from 'react-router-dom';
import { 
  History, 
  CheckCircle, 
  XCircle, 
  RotateCcw,
  Clock,
  Download,
  Search
} from 'lucide-react';
import { formatDistanceToNow } from 'date-fns';
import clsx from 'clsx';
import { api, UpdateHistoryItem } from '../services/api';
import { Card } from '../components/ui/Card';
import { Button } from '../components/ui/Button';
import { Badge } from '../components/ui/Badge';
import { Input } from '../components/ui/Input';
import { Select } from '../components/ui/Select';

export function UpdateHistory() {
  const [statusFilter, setStatusFilter] = useState('all');
  const [search, setSearch] = useState('');

  const { data: history, isLoading } = useQuery({
    queryKey: ['history'],
    queryFn: api.getUpdateHistory,
  });

  const filteredHistory = history?.filter(item => {
    if (statusFilter !== 'all') {
      const itemStatus = item.rolled_back ? 'rolled_back' : item.status;
      if (itemStatus !== statusFilter) return false;
    }
    if (search) {
      const searchLower = search.toLowerCase();
      return (
        item.container_name?.toLowerCase().includes(searchLower) ||
        item.old_image?.toLowerCase().includes(searchLower) ||
        item.new_image?.toLowerCase().includes(searchLower)
      );
    }
    return true;
  }) || [];

  // Stats
  const stats = {
    total: history?.length || 0,
    completed: history?.filter(h => h.status === 'completed' || h.status === 'success').length || 0,
    failed: history?.filter(h => h.status === 'failed').length || 0,
    rolledBack: history?.filter(h => h.rolled_back).length || 0,
  };

  return (
    <div className="space-y-6 animate-fade-in">
      {/* Header */}
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div>
          <h1 className="text-2xl lg:text-3xl font-bold text-white">Update History</h1>
          <p className="mt-1 text-slate-400">Track all container update operations</p>
        </div>
        <Button variant="secondary" icon={<Download className="w-4 h-4" />}>
          Export
        </Button>
      </div>

      {/* Stats */}
      <div className="grid grid-cols-2 lg:grid-cols-4 gap-4">
        <StatCard value={stats.total} label="Total Updates" color="cyan" />
        <StatCard value={stats.completed} label="Successful" color="emerald" />
        <StatCard value={stats.failed} label="Failed" color="red" />
        <StatCard value={stats.rolledBack} label="Rolled Back" color="amber" />
      </div>

      {/* Filters */}
      <div className="flex flex-col sm:flex-row gap-4">
        <div className="flex-1">
          <Input
            placeholder="Search by container or image..."
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            icon={<Search className="w-4 h-4" />}
          />
        </div>
        <Select value={statusFilter} onChange={(e) => setStatusFilter(e.target.value)}>
          <option value="all">All Status</option>
          <option value="completed">Completed</option>
          <option value="success">Success</option>
          <option value="failed">Failed</option>
          <option value="rolled_back">Rolled Back</option>
        </Select>
      </div>

      {/* History List */}
      <Card padding="none">
        {isLoading ? (
          <div className="p-8 text-center text-slate-400">
            <Clock className="w-8 h-8 mx-auto mb-3 animate-spin" />
            Loading history...
          </div>
        ) : filteredHistory.length === 0 ? (
          <div className="p-12 text-center">
            <History className="w-12 h-12 mx-auto mb-4 text-slate-600" />
            <p className="text-white font-medium">No update history</p>
            <p className="text-sm text-slate-500 mt-1">
              {search || statusFilter !== 'all' ? 'Try adjusting your filters' : 'Updates will appear here once performed'}
            </p>
          </div>
        ) : (
          <div className="divide-y divide-slate-800">
            {filteredHistory.map((item, index) => (
              <HistoryItem key={item.id} item={item} index={index} />
            ))}
          </div>
        )}
      </Card>
    </div>
  );
}

interface StatCardProps {
  value: number;
  label: string;
  color: 'cyan' | 'emerald' | 'red' | 'amber';
}

function StatCard({ value, label, color }: StatCardProps) {
  const colors = {
    cyan: 'text-cyan-400',
    emerald: 'text-emerald-400',
    red: 'text-red-400',
    amber: 'text-amber-400',
  };

  return (
    <Card>
      <div className="text-center">
        <p className={clsx('text-3xl font-bold', colors[color])}>{value}</p>
        <p className="text-sm text-slate-400 mt-1">{label}</p>
      </div>
    </Card>
  );
}

interface HistoryItemProps {
  item: UpdateHistoryItem;
  index: number;
}

function HistoryItem({ item, index }: HistoryItemProps) {
  const statusConfig = {
    success: {
      icon: CheckCircle,
      color: 'text-emerald-400',
      bg: 'bg-emerald-500/20',
      label: 'Success',
    },
    completed: {
      icon: CheckCircle,
      color: 'text-emerald-400',
      bg: 'bg-emerald-500/20',
      label: 'Completed',
    },
    failed: {
      icon: XCircle,
      color: 'text-red-400',
      bg: 'bg-red-500/20',
      label: 'Failed',
    },
    rolled_back: {
      icon: RotateCcw,
      color: 'text-amber-400',
      bg: 'bg-amber-500/20',
      label: 'Rolled Back',
    },
  };

  const status = item.rolled_back ? 'rolled_back' : item.status;
  const config = statusConfig[status as keyof typeof statusConfig] || statusConfig.failed;
  const Icon = config.icon;
  const createdAt = item.created_at || item.completed_at || item.started_at;

  return (
    <div 
      className="p-4 hover:bg-slate-800/50 transition-colors animate-fade-in"
      style={{ animationDelay: `${index * 30}ms` }}
    >
      <div className="flex items-start gap-4">
        <div className={clsx('w-10 h-10 rounded-lg flex items-center justify-center shrink-0', config.bg)}>
          <Icon className={clsx('w-5 h-5', config.color)} />
        </div>
        
        <div className="flex-1 min-w-0">
          <div className="flex items-center gap-3 flex-wrap">
            <Link 
              to={`/containers/${item.container_id}`}
              className="font-medium text-white hover:text-cyan-400 transition-colors"
            >
              {item.container_name}
            </Link>
            <Badge variant={config.color.includes('emerald') ? 'success' : config.color.includes('red') ? 'danger' : 'warning'}>
              {config.label}
            </Badge>
          </div>
          
          <div className="mt-1 text-sm text-slate-400 font-mono">
            {item.old_image} → {item.new_image}
          </div>
          
          {item.error && (
            <div className="mt-2 text-sm text-red-400 bg-red-500/10 px-3 py-2 rounded-lg">
              {item.error}
            </div>
          )}
          
          <div className="mt-3 flex items-center gap-4 text-xs text-slate-500 flex-wrap">
            <span>{item.host_name || item.host}</span>
            {createdAt && (
              <span className="flex items-center gap-1">
                <Clock className="w-3 h-3" />
                {formatDistanceToNow(new Date(createdAt), { addSuffix: true })}
              </span>
            )}
            {(item.duration || item.duration_ms) && (
              <span>{Math.round((item.duration || item.duration_ms) / 1000)}s duration</span>
            )}
            {item.health_passed && (
              <span className="text-emerald-400 flex items-center gap-1">
                <CheckCircle className="w-3 h-3" />
                Health check passed
              </span>
            )}
          </div>
        </div>
      </div>
    </div>
  );
}
