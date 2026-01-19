import { useEffect, useRef, useState } from 'react';
import { Terminal as TerminalIcon, X, Maximize2, Minimize2 } from 'lucide-react';
import { Button } from './ui/Button';

interface TerminalProps {
  containerId: string;
  containerName: string;
  onClose: () => void;
}

export function Terminal({ containerId, containerName, onClose }: TerminalProps) {
  const [connected, setConnected] = useState(false);
  const [output, setOutput] = useState<string[]>([]);
  const [input, setInput] = useState('');
  const [isFullscreen, setIsFullscreen] = useState(false);
  const wsRef = useRef<WebSocket | null>(null);
  const terminalRef = useRef<HTMLDivElement>(null);
  const inputRef = useRef<HTMLInputElement>(null);

  useEffect(() => {
    // Connect to WebSocket
    const wsUrl = `${window.location.protocol === 'https:' ? 'wss:' : 'ws:'}//${window.location.host}/api/v1/containers/${containerId}/exec`;
    const ws = new WebSocket(wsUrl);

    ws.onopen = () => {
      setConnected(true);
      setOutput(prev => [...prev, '\x1b[32mConnected to container\x1b[0m\n']);
    };

    ws.onmessage = (event) => {
      if (typeof event.data === 'string') {
        setOutput(prev => [...prev, event.data]);
      } else {
        // Handle binary data
        const reader = new FileReader();
        reader.onload = () => {
          if (typeof reader.result === 'string') {
            setOutput(prev => [...prev, reader.result as string]);
          }
        };
        reader.readAsText(event.data);
      }
    };

    ws.onclose = () => {
      setConnected(false);
      setOutput(prev => [...prev, '\n\x1b[31mDisconnected from container\x1b[0m\n']);
    };

    ws.onerror = (error) => {
      console.error('WebSocket error:', error);
      setOutput(prev => [...prev, '\n\x1b[31mConnection error\x1b[0m\n']);
    };

    wsRef.current = ws;

    return () => {
      ws.close();
    };
  }, [containerId]);

  useEffect(() => {
    // Auto-scroll to bottom
    if (terminalRef.current) {
      terminalRef.current.scrollTop = terminalRef.current.scrollHeight;
    }
  }, [output]);

  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === 'Enter') {
      e.preventDefault();
      if (wsRef.current && connected) {
        wsRef.current.send(input + '\n');
        setInput('');
      }
    }
  };

  const focusInput = () => {
    inputRef.current?.focus();
  };

  // Parse ANSI colors (simplified)
  const parseAnsi = (text: string) => {
    return text
      .replace(/\x1b\[32m/g, '<span class="text-emerald-400">')
      .replace(/\x1b\[31m/g, '<span class="text-red-400">')
      .replace(/\x1b\[33m/g, '<span class="text-amber-400">')
      .replace(/\x1b\[34m/g, '<span class="text-blue-400">')
      .replace(/\x1b\[0m/g, '</span>')
      .replace(/\x1b\[\d+m/g, '');
  };

  return (
    <div
      className={`${
        isFullscreen
          ? 'fixed inset-0 z-50'
          : 'fixed bottom-4 right-4 w-[600px] h-[400px] z-40'
      } bg-slate-950 rounded-lg border border-slate-800 shadow-2xl flex flex-col animate-slide-in-up`}
    >
      {/* Header */}
      <div className="flex items-center justify-between px-4 py-2 border-b border-slate-800 bg-slate-900 rounded-t-lg">
        <div className="flex items-center gap-3">
          <TerminalIcon className="w-4 h-4 text-cyan-400" />
          <span className="text-sm font-medium text-white">Terminal: {containerName}</span>
          <span
            className={`w-2 h-2 rounded-full ${connected ? 'bg-emerald-400' : 'bg-red-400'}`}
          />
        </div>
        <div className="flex items-center gap-1">
          <Button
            size="sm"
            variant="ghost"
            icon={isFullscreen ? <Minimize2 className="w-4 h-4" /> : <Maximize2 className="w-4 h-4" />}
            onClick={() => setIsFullscreen(!isFullscreen)}
          />
          <Button
            size="sm"
            variant="ghost"
            icon={<X className="w-4 h-4" />}
            onClick={onClose}
          />
        </div>
      </div>

      {/* Terminal Output */}
      <div
        ref={terminalRef}
        className="flex-1 p-4 overflow-y-auto font-mono text-sm bg-slate-950 cursor-text"
        onClick={focusInput}
      >
        {output.map((line, i) => (
          <div
            key={i}
            className="whitespace-pre-wrap text-slate-300"
            dangerouslySetInnerHTML={{ __html: parseAnsi(line) }}
          />
        ))}
        
        {/* Input Line */}
        {connected && (
          <div className="flex items-center">
            <span className="text-emerald-400">$</span>
            <input
              ref={inputRef}
              type="text"
              value={input}
              onChange={(e) => setInput(e.target.value)}
              onKeyDown={handleKeyDown}
              className="flex-1 ml-2 bg-transparent border-none outline-none text-white font-mono text-sm"
              autoFocus
            />
          </div>
        )}
      </div>

      {/* Footer */}
      <div className="px-4 py-2 border-t border-slate-800 bg-slate-900 rounded-b-lg">
        <p className="text-xs text-slate-500">
          {connected ? 'Connected. Type commands and press Enter.' : 'Connecting...'}
        </p>
      </div>
    </div>
  );
}
