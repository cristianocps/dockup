import { useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { 
  Image as ImageIcon, 
  Trash2, 
  HardDrive, 
  RefreshCw,
  Download,
  AlertTriangle
} from 'lucide-react';
import { api, Image } from '../services/api';
import { Card } from '../components/ui/Card';
import { Button } from '../components/ui/Button';
import { Badge } from '../components/ui/Badge';
import { Modal } from '../components/ui/Modal';
import { formatDistanceToNow } from 'date-fns';

export function Images() {
  const [cleanupModal, setCleanupModal] = useState(false);
  const queryClient = useQueryClient();

  const { data: images, isLoading } = useQuery({
    queryKey: ['images'],
    queryFn: api.getImages,
  });

  const cleanupMutation = useMutation({
    mutationFn: api.cleanupImages,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['images'] });
      setCleanupModal(false);
    },
  });

  const formatSize = (bytes: number) => {
    const sizes = ['B', 'KB', 'MB', 'GB'];
    if (bytes === 0) return '0 B';
    const i = Math.floor(Math.log(bytes) / Math.log(1024));
    return `${(bytes / Math.pow(1024, i)).toFixed(1)} ${sizes[i]}`;
  };

  const totalSize = images?.reduce((acc, img) => acc + img.size, 0) || 0;
  const unusedImages = images?.filter(img => (img.containers_count || 0) === 0) || [];

  return (
    <div className="space-y-6 animate-fade-in">
      {/* Header */}
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div>
          <h1 className="text-2xl lg:text-3xl font-bold text-white">Images</h1>
          <p className="mt-1 text-slate-400">Manage Docker images on your hosts</p>
        </div>
        <div className="flex gap-3">
          <Button variant="secondary" icon={<RefreshCw className="w-4 h-4" />}>
            Pull Updates
          </Button>
          <Button 
            variant="danger" 
            icon={<Trash2 className="w-4 h-4" />}
            onClick={() => setCleanupModal(true)}
            disabled={unusedImages.length === 0}
          >
            Cleanup ({unusedImages.length})
          </Button>
        </div>
      </div>

      {/* Stats */}
      <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
        <Card>
          <div className="flex items-center gap-4">
            <div className="p-3 rounded-xl bg-cyan-500/10 border border-cyan-500/20">
              <ImageIcon className="w-6 h-6 text-cyan-400" />
            </div>
            <div>
              <p className="text-2xl font-bold text-white">{images?.length || 0}</p>
              <p className="text-sm text-slate-400">Total Images</p>
            </div>
          </div>
        </Card>
        <Card>
          <div className="flex items-center gap-4">
            <div className="p-3 rounded-xl bg-purple-500/10 border border-purple-500/20">
              <HardDrive className="w-6 h-6 text-purple-400" />
            </div>
            <div>
              <p className="text-2xl font-bold text-white">{formatSize(totalSize)}</p>
              <p className="text-sm text-slate-400">Total Size</p>
            </div>
          </div>
        </Card>
        <Card>
          <div className="flex items-center gap-4">
            <div className="p-3 rounded-xl bg-amber-500/10 border border-amber-500/20">
              <AlertTriangle className="w-6 h-6 text-amber-400" />
            </div>
            <div>
              <p className="text-2xl font-bold text-white">{unusedImages.length}</p>
              <p className="text-sm text-slate-400">Unused Images</p>
            </div>
          </div>
        </Card>
      </div>

      {/* Images Table */}
      <Card padding="none">
        <div className="overflow-x-auto">
          <table className="w-full">
            <thead>
              <tr className="border-b border-slate-800">
                <th className="text-left px-6 py-4 text-sm font-medium text-slate-400">Image</th>
                <th className="text-left px-6 py-4 text-sm font-medium text-slate-400">Tag</th>
                <th className="text-left px-6 py-4 text-sm font-medium text-slate-400">Size</th>
                <th className="text-left px-6 py-4 text-sm font-medium text-slate-400">Created</th>
                <th className="text-left px-6 py-4 text-sm font-medium text-slate-400">In Use</th>
                <th className="text-right px-6 py-4 text-sm font-medium text-slate-400">Actions</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-800">
              {isLoading ? (
                Array.from({ length: 5 }).map((_, i) => (
                  <tr key={i}>
                    <td colSpan={6} className="px-6 py-4">
                      <div className="h-4 bg-slate-800 rounded animate-pulse" />
                    </td>
                  </tr>
                ))
              ) : images?.length === 0 ? (
                <tr>
                  <td colSpan={6} className="px-6 py-12 text-center text-slate-400">
                    <ImageIcon className="w-12 h-12 mx-auto mb-3 opacity-50" />
                    <p>No images found</p>
                  </td>
                </tr>
              ) : (
                images?.map((image) => (
                  <ImageRow key={image.id} image={image} formatSize={formatSize} />
                ))
              )}
            </tbody>
          </table>
        </div>
      </Card>

      {/* Cleanup Modal */}
      <Modal
        isOpen={cleanupModal}
        onClose={() => setCleanupModal(false)}
        title="Cleanup Unused Images"
      >
        <div className="space-y-4">
          <p className="text-slate-300">
            This will remove {unusedImages.length} unused images and free up approximately{' '}
            <span className="font-semibold text-white">
              {formatSize(unusedImages.reduce((acc, img) => acc + img.size, 0))}
            </span>{' '}
            of disk space.
          </p>
          <div className="flex justify-end gap-3">
            <Button variant="ghost" onClick={() => setCleanupModal(false)}>
              Cancel
            </Button>
            <Button
              variant="danger"
              loading={cleanupMutation.isPending}
              onClick={() => cleanupMutation.mutate()}
            >
              Cleanup Images
            </Button>
          </div>
        </div>
      </Modal>
    </div>
  );
}

interface ImageRowProps {
  image: Image;
  formatSize: (bytes: number) => string;
}

function ImageRow({ image, formatSize }: ImageRowProps) {
  const tag = image.repo_tags?.[0] || '<none>';
  const [repo, tagName] = tag.includes(':') ? tag.split(':') : [tag, 'latest'];
  const isUnused = (image.containers_count || 0) === 0;

  return (
    <tr className="hover:bg-slate-800/50 transition-colors">
      <td className="px-6 py-4">
        <div className="flex items-center gap-3">
          <div className="w-8 h-8 rounded bg-slate-800 flex items-center justify-center">
            <ImageIcon className="w-4 h-4 text-slate-400" />
          </div>
          <div>
            <p className="font-medium text-white">{repo}</p>
            <p className="text-xs text-slate-500 font-mono">{image.id.slice(7, 19)}</p>
          </div>
        </div>
      </td>
      <td className="px-6 py-4">
        <Badge variant="info">{tagName}</Badge>
      </td>
      <td className="px-6 py-4 text-slate-300">{formatSize(image.size)}</td>
      <td className="px-6 py-4 text-slate-400 text-sm">
        {formatDistanceToNow(new Date(image.created), { addSuffix: true })}
      </td>
      <td className="px-6 py-4">
        {isUnused ? (
          <Badge variant="warning">Unused</Badge>
        ) : (
          <Badge variant="success">{image.containers_count} containers</Badge>
        )}
      </td>
      <td className="px-6 py-4 text-right">
        <div className="flex justify-end gap-2">
          <Button size="sm" variant="ghost" icon={<Download className="w-4 h-4" />}>
            Pull
          </Button>
          {isUnused && (
            <Button size="sm" variant="ghost" icon={<Trash2 className="w-4 h-4 text-red-400" />} />
          )}
        </div>
      </td>
    </tr>
  );
}
