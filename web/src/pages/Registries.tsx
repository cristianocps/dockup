import { useState } from 'react';
import { 
  Database, 
  Plus, 
  CheckCircle,
  XCircle,
  AlertTriangle,
  RefreshCw,
  Edit2,
  Trash2,
  Key
} from 'lucide-react';
import { Card, CardHeader, CardTitle, CardContent } from '../components/ui/Card';
import { Button } from '../components/ui/Button';
import { Badge } from '../components/ui/Badge';
import { Modal } from '../components/ui/Modal';
import { Input } from '../components/ui/Input';
import { Select } from '../components/ui/Select';

export function Registries() {
  const [showAddModal, setShowAddModal] = useState(false);

  // Mock data for registries
  const registries = [
    {
      id: '1',
      name: 'Docker Hub',
      type: 'dockerhub',
      url: 'https://registry.hub.docker.com',
      status: 'connected',
      imagesCount: 45,
      lastSync: new Date(Date.now() - 5 * 60 * 1000),
    },
    {
      id: '2',
      name: 'GitHub Container Registry',
      type: 'ghcr',
      url: 'https://ghcr.io',
      status: 'connected',
      imagesCount: 12,
      lastSync: new Date(Date.now() - 10 * 60 * 1000),
    },
    {
      id: '3',
      name: 'Private Registry',
      type: 'private',
      url: 'https://registry.example.com',
      status: 'error',
      imagesCount: 0,
      error: 'Authentication failed',
      lastSync: new Date(Date.now() - 60 * 60 * 1000),
    },
  ];

  const getStatusIcon = (status: string) => {
    switch (status) {
      case 'connected':
        return <CheckCircle className="w-5 h-5 text-emerald-400" />;
      case 'error':
        return <XCircle className="w-5 h-5 text-red-400" />;
      default:
        return <AlertTriangle className="w-5 h-5 text-amber-400" />;
    }
  };

  const getRegistryIcon = (_type: string) => {
    return <Database className="w-6 h-6 text-cyan-400" />;
  };

  return (
    <div className="space-y-6 animate-fade-in">
      {/* Header */}
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div>
          <h1 className="text-2xl lg:text-3xl font-bold text-white">Registries</h1>
          <p className="mt-1 text-slate-400">Manage container image registries</p>
        </div>
        <Button icon={<Plus className="w-4 h-4" />} onClick={() => setShowAddModal(true)}>
          Add Registry
        </Button>
      </div>

      {/* Registry Cards */}
      <div className="grid grid-cols-1 lg:grid-cols-2 xl:grid-cols-3 gap-6">
        {registries.map((registry) => (
          <Card key={registry.id} className={registry.status === 'error' ? 'border-red-500/30' : ''}>
            <CardHeader>
              <div className="flex items-center gap-3">
                <div className="p-2 rounded-lg bg-slate-800">
                  {getRegistryIcon(registry.type)}
                </div>
                <div>
                  <CardTitle className="text-base">{registry.name}</CardTitle>
                  <p className="text-xs text-slate-500">{registry.type}</p>
                </div>
              </div>
              <div className="flex gap-2">
                <Button size="sm" variant="ghost" icon={<RefreshCw className="w-4 h-4" />} />
                <Button size="sm" variant="ghost" icon={<Edit2 className="w-4 h-4" />} />
                <Button size="sm" variant="ghost" icon={<Trash2 className="w-4 h-4 text-red-400" />} />
              </div>
            </CardHeader>
            <CardContent>
              <div className="space-y-4">
                {/* Status */}
                <div className="flex items-center justify-between">
                  <span className="text-sm text-slate-400">Status</span>
                  <div className="flex items-center gap-2">
                    {getStatusIcon(registry.status)}
                    <span className={`text-sm font-medium ${
                      registry.status === 'connected' ? 'text-emerald-400' :
                      registry.status === 'error' ? 'text-red-400' : 'text-amber-400'
                    }`}>
                      {registry.status === 'connected' ? 'Connected' :
                       registry.status === 'error' ? 'Error' : 'Warning'}
                    </span>
                  </div>
                </div>

                {/* Error Message */}
                {registry.error && (
                  <div className="p-3 bg-red-500/10 border border-red-500/20 rounded-lg">
                    <p className="text-sm text-red-400">{registry.error}</p>
                  </div>
                )}

                {/* URL */}
                <div className="flex items-center justify-between">
                  <span className="text-sm text-slate-400">URL</span>
                  <span className="text-sm text-slate-300 font-mono truncate max-w-48">
                    {registry.url}
                  </span>
                </div>

                {/* Images Count */}
                <div className="flex items-center justify-between">
                  <span className="text-sm text-slate-400">Images</span>
                  <Badge variant="info">{registry.imagesCount} tracked</Badge>
                </div>

                {/* Last Sync */}
                <div className="flex items-center justify-between">
                  <span className="text-sm text-slate-400">Last Sync</span>
                  <span className="text-sm text-slate-500">
                    {Math.round((Date.now() - registry.lastSync.getTime()) / 60000)}m ago
                  </span>
                </div>

                {/* Actions */}
                <div className="pt-4 border-t border-slate-800 flex gap-2">
                  <Button size="sm" variant="secondary" className="flex-1">
                    <Key className="w-4 h-4 mr-2" />
                    Credentials
                  </Button>
                  <Button size="sm" variant="secondary" className="flex-1">
                    <RefreshCw className="w-4 h-4 mr-2" />
                    Sync
                  </Button>
                </div>
              </div>
            </CardContent>
          </Card>
        ))}
      </div>

      {/* Add Registry Modal */}
      <Modal
        isOpen={showAddModal}
        onClose={() => setShowAddModal(false)}
        title="Add Registry"
        size="md"
      >
        <div className="space-y-4">
          <div>
            <label className="block text-sm font-medium text-slate-300 mb-2">Registry Type</label>
            <Select>
              <option value="dockerhub">Docker Hub</option>
              <option value="ghcr">GitHub Container Registry</option>
              <option value="gcr">Google Container Registry</option>
              <option value="ecr">Amazon ECR</option>
              <option value="acr">Azure Container Registry</option>
              <option value="private">Private Registry</option>
            </Select>
          </div>
          <div>
            <label className="block text-sm font-medium text-slate-300 mb-2">Name</label>
            <Input placeholder="e.g., My Registry" />
          </div>
          <div>
            <label className="block text-sm font-medium text-slate-300 mb-2">URL</label>
            <Input placeholder="https://registry.example.com" />
          </div>
          <div>
            <label className="block text-sm font-medium text-slate-300 mb-2">Username</label>
            <Input placeholder="Username or access key" />
          </div>
          <div>
            <label className="block text-sm font-medium text-slate-300 mb-2">Password / Token</label>
            <Input type="password" placeholder="Password or access token" />
          </div>
          <div className="flex justify-end gap-3 pt-4">
            <Button variant="ghost" onClick={() => setShowAddModal(false)}>Cancel</Button>
            <Button>Add Registry</Button>
          </div>
        </div>
      </Modal>
    </div>
  );
}
