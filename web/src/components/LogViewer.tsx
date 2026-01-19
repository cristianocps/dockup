import { useEffect, useRef, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { 
  Terminal, 
  Download, 
  Search, 
  Pause, 
  Play,
  ArrowDown,
  X
} from 'lucide-react';
import { api } from '../services/api';
import { Button } from './ui/Button';
import { Input } from './ui/Input';
import { Badge } from './ui/Badge';
import { Card } from './ui/Card';
import clsx from 'clsx';

interface LogViewerProps {
  containerId: string;
  containerName: string;
  onOpenTerminal?: () => void;
}

export function LogViewer({ containerId, containerName, onOpenTerminal }: LogViewerProps) {
  const [isPaused, setIsPaused] = useState(false);
  const [search, setSearch] = useState('');
  const [autoScroll, setAutoScroll] = useState(true);
  const [isStreaming, setIsStreaming] = useState(false);
  const [streamLogs, setStreamLogs] = useState<string[]>([]);
  const logContainerRef = useRef<HTMLDivElement>(null);
  const wsRef = useRef<WebSocket | null>(null);

  // Fetch initial logs
  const { data: initialLogs, isLoading } = useQuery({
    queryKey: ['containerLogs', containerId],
    queryFn: () => api.getContainerLogs(containerId, '200'),
    refetchInterval: isPaused ? false : 5000,
  });

  // WebSocket for live streaming
  useEffect(() => {
    if (isPaused) {
      wsRef.current?.close();
      setIsStreaming(false);
      return;
    }

    const wsUrl = `${window.location.protocol === 'https:' ? 'wss:' : 'ws:'}//${window.location.host}/api/v1/containers/${containerId}/logs`;
    
    try {
      const ws = new WebSocket(wsUrl);
      
      ws.onopen = () => {
        setIsStreaming(true);
      };

      ws.onmessage = (event) => {
        if (typeof event.data === 'string') {
          setStreamLogs(prev => [...prev.slice(-500), event.data]);
        }
      };

      ws.onclose = () => {
        setIsStreaming(false);
      };

      ws.onerror = () => {
        setIsStreaming(false);
      };

      wsRef.current = ws;
    } catch (e) {
      // WebSocket not available, fall back to polling
      setIsStreaming(false);
    }

    return () => {
      wsRef.current?.close();
    };
  }, [containerId, isPaused]);

  // Auto-scroll
  useEffect(() => {
    if (autoScroll && logContainerRef.current) {
      logContainerRef.current.scrollTop = logContainerRef.current.scrollHeight;
    }
  }, [initialLogs, streamLogs, autoScroll]);

  // Combine and filter logs
  const allLogs = [
    ...(initialLogs || []).map(l => l.line),
    ...streamLogs
  ];

  const filteredLogs = search
    ? allLogs.filter(line => line.toLowerCase().includes(search.toLowerCase()))
    : allLogs;

  // Parse log level
  const getLogLevel = (line: string): 'info' | 'warn' | 'error' | 'debug' => {
    const lower = line.toLowerCase();
    if (lower.includes('error') || lower.includes('fatal') || lower.includes('panic')) return 'error';
    if (lower.includes('warn') || lower.includes('warning')) return 'warn';
    if (lower.includes('debug')) return 'debug';
    return 'info';
  };

  const levelColors = {
    info: 'text-slate-300',
    warn: 'text-amber-400',
    error: 'text-red-400',
    debug: 'text-slate-500',
  };

  const handleScroll = () => {
    if (logContainerRef.current) {
      const { scrollTop, scrollHeight, clientHeight } = logContainerRef.current;
      const isAtBottom = scrollHeight - scrollTop - clientHeight < 50;
      setAutoScroll(isAtBottom);
    }
  };

  const scrollToBottom = () => {
    if (logContainerRef.current) {
      logContainerRef.current.scrollTop = logContainerRef.current.scrollHeight;
      setAutoScroll(true);
    }
  };

  const downloadLogs = () => {
    const blob = new Blob([allLogs.join('\n')], { type: 'text/plain' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = `${containerName}-logs.txt`;
    a.click();
    URL.revokeObjectURL(url);
  };

  return (
    <Card padding="none">
      {/* Header */}
      <div className="flex items-center justify-between px-4 py-3 border-b border-slate-800">
        <div className="flex items-center gap-3">
          <Terminal className="w-4 h-4 text-slate-400" />
          <span className="text-sm text-slate-400">Container Logs</span>
          {isStreaming && (
            <Badge variant="success" dot size="sm">Live</Badge>
          )}
        </div>
        <div className="flex items-center gap-2">
          <Button
            size="sm"
            variant="ghost"
            icon={isPaused ? <Play className="w-4 h-4" /> : <Pause className="w-4 h-4" />}
            onClick={() => setIsPaused(!isPaused)}
          >
            {isPaused ? 'Resume' : 'Pause'}
          </Button>
          <Button
            size="sm"
            variant="ghost"
            icon={<Download className="w-4 h-4" />}
            onClick={downloadLogs}
          >
            Download
          </Button>
          {onOpenTerminal && (
            <Button
              size="sm"
              variant="secondary"
              icon={<Terminal className="w-4 h-4" />}
              onClick={onOpenTerminal}
            >
              Terminal
            </Button>
          )}
        </div>
      </div>

      {/* Search */}
      <div className="px-4 py-2 border-b border-slate-800">
        <div className="relative">
          <Input
            placeholder="Search logs..."
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            icon={<Search className="w-4 h-4" />}
          />
          {search && (
            <button
              onClick={() => setSearch('')}
              className="absolute right-3 top-1/2 -translate-y-1/2 text-slate-400 hover:text-white"
            >
              <X className="w-4 h-4" />
            </button>
          )}
        </div>
      </div>

      {/* Log Output */}
      <div
        ref={logContainerRef}
        className="h-96 overflow-y-auto bg-slate-950 font-mono text-sm"
        onScroll={handleScroll}
      >
        {isLoading ? (
          <div className="p-4 text-center text-slate-400">Loading logs...</div>
        ) : filteredLogs.length === 0 ? (
          <div className="p-4 text-center text-slate-400">
            {search ? 'No logs match your search' : 'No logs available'}
          </div>
        ) : (
          filteredLogs.map((line, i) => {
            const level = getLogLevel(line);
            return (
              <div
                key={i}
                className={clsx(
                  'px-4 py-0.5 hover:bg-slate-800/50 transition-colors',
                  levelColors[level]
                )}
              >
                {line}
              </div>
            );
          })
        )}
      </div>

      {/* Footer */}
      <div className="flex items-center justify-between px-4 py-2 border-t border-slate-800 text-sm text-slate-500">
        <span>{filteredLogs.length} lines</span>
        <div className="flex items-center gap-2">
          {!autoScroll && (
            <Button
              size="sm"
              variant="ghost"
              icon={<ArrowDown className="w-4 h-4" />}
              onClick={scrollToBottom}
            >
              Scroll to bottom
            </Button>
          )}
          {isPaused && <Badge variant="warning">Paused</Badge>}
        </div>
      </div>
    </Card>
  );
}
