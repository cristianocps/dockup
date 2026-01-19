import { useState, useMemo } from 'react';
import { 
  Plus, 
  Trash2, 
  Eye, 
  EyeOff, 
  Save,
  AlertTriangle,
  Search,
  Copy,
  Check
} from 'lucide-react';
import { Card, CardHeader, CardTitle, CardContent, CardFooter } from './ui/Card';
import { Button } from './ui/Button';
import { Input } from './ui/Input';
import { Badge } from './ui/Badge';
import clsx from 'clsx';

interface EnvVar {
  key: string;
  value: string;
  isSecret?: boolean;
  isNew?: boolean;
  isModified?: boolean;
  isDeleted?: boolean;
}

interface EnvEditorProps {
  envVars: string[];
  readOnly?: boolean;
  onSave?: (envVars: string[]) => void;
}

export function EnvEditor({ envVars: initialEnvVars, readOnly = false, onSave }: EnvEditorProps) {
  const [search, setSearch] = useState('');
  const [showSecrets, setShowSecrets] = useState(false);
  const [copiedKey, setCopiedKey] = useState<string | null>(null);

  // Parse environment variables
  const [envVars, setEnvVars] = useState<EnvVar[]>(() => {
    return initialEnvVars.map(env => {
      const eqIndex = env.indexOf('=');
      const key = eqIndex > -1 ? env.substring(0, eqIndex) : env;
      const value = eqIndex > -1 ? env.substring(eqIndex + 1) : '';
      const isSecret = /password|secret|key|token|api_key|auth|credential/i.test(key);
      return { key, value, isSecret };
    });
  });

  // Filter variables
  const filteredVars = useMemo(() => {
    return envVars.filter(env => {
      if (env.isDeleted) return false;
      if (!search) return true;
      return (
        env.key.toLowerCase().includes(search.toLowerCase()) ||
        env.value.toLowerCase().includes(search.toLowerCase())
      );
    });
  }, [envVars, search]);

  // Check for changes
  const hasChanges = useMemo(() => {
    return envVars.some(env => env.isNew || env.isModified || env.isDeleted);
  }, [envVars]);

  const handleKeyChange = (index: number, newKey: string) => {
    setEnvVars(prev => prev.map((env, i) => {
      if (i === index) {
        return { ...env, key: newKey, isModified: !env.isNew };
      }
      return env;
    }));
  };

  const handleValueChange = (index: number, newValue: string) => {
    setEnvVars(prev => prev.map((env, i) => {
      if (i === index) {
        return { ...env, value: newValue, isModified: !env.isNew };
      }
      return env;
    }));
  };

  const handleDelete = (index: number) => {
    setEnvVars(prev => prev.map((env, i) => {
      if (i === index) {
        if (env.isNew) {
          return null as any;
        }
        return { ...env, isDeleted: true };
      }
      return env;
    }).filter(Boolean));
  };

  const handleAdd = () => {
    setEnvVars(prev => [...prev, { key: '', value: '', isNew: true }]);
  };

  const handleSave = () => {
    const result = envVars
      .filter(env => !env.isDeleted && env.key)
      .map(env => `${env.key}=${env.value}`);
    onSave?.(result);
  };

  const copyValue = (key: string, value: string) => {
    navigator.clipboard.writeText(value);
    setCopiedKey(key);
    setTimeout(() => setCopiedKey(null), 2000);
  };

  return (
    <Card padding="none">
      <CardHeader className="px-6 pt-6">
        <CardTitle className="flex items-center gap-2">
          Environment Variables
          <Badge variant="default">{filteredVars.length}</Badge>
        </CardTitle>
        <div className="flex items-center gap-2">
          <Button
            size="sm"
            variant="ghost"
            icon={showSecrets ? <EyeOff className="w-4 h-4" /> : <Eye className="w-4 h-4" />}
            onClick={() => setShowSecrets(!showSecrets)}
          >
            {showSecrets ? 'Hide' : 'Show'} Secrets
          </Button>
          {!readOnly && (
            <Button size="sm" variant="secondary" icon={<Plus className="w-4 h-4" />} onClick={handleAdd}>
              Add
            </Button>
          )}
        </div>
      </CardHeader>

      <div className="px-6 pb-4">
        <Input
          placeholder="Search variables..."
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          icon={<Search className="w-4 h-4" />}
        />
      </div>

      <CardContent className="px-0">
        <div className="max-h-96 overflow-y-auto">
          {filteredVars.length === 0 ? (
            <div className="px-6 py-8 text-center text-slate-400">
              {search ? 'No variables match your search' : 'No environment variables'}
            </div>
          ) : (
            <table className="w-full">
              <thead>
                <tr className="border-b border-slate-800">
                  <th className="text-left px-6 py-3 text-sm font-medium text-slate-400 w-1/3">Key</th>
                  <th className="text-left px-6 py-3 text-sm font-medium text-slate-400">Value</th>
                  <th className="w-24"></th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-800">
                {filteredVars.map((env, index) => {
                  const realIndex = envVars.indexOf(env);
                  return (
                    <tr
                      key={`${env.key}-${index}`}
                      className={clsx(
                        'group transition-colors',
                        env.isNew && 'bg-emerald-500/5',
                        env.isModified && 'bg-amber-500/5'
                      )}
                    >
                      <td className="px-6 py-2">
                        {readOnly ? (
                          <span className="font-mono text-sm text-cyan-400">{env.key}</span>
                        ) : (
                          <input
                            type="text"
                            value={env.key}
                            onChange={(e) => handleKeyChange(realIndex, e.target.value)}
                            className="w-full bg-transparent border-none text-cyan-400 font-mono text-sm focus:outline-none focus:ring-1 focus:ring-cyan-500 rounded px-2 py-1"
                            placeholder="KEY"
                          />
                        )}
                      </td>
                      <td className="px-6 py-2">
                        <div className="flex items-center gap-2">
                          {readOnly ? (
                            <span className="font-mono text-sm text-slate-300">
                              {env.isSecret && !showSecrets ? '••••••••' : env.value || '""'}
                            </span>
                          ) : (
                            <input
                              type={env.isSecret && !showSecrets ? 'password' : 'text'}
                              value={env.value}
                              onChange={(e) => handleValueChange(realIndex, e.target.value)}
                              className="w-full bg-transparent border-none text-slate-300 font-mono text-sm focus:outline-none focus:ring-1 focus:ring-cyan-500 rounded px-2 py-1"
                              placeholder="value"
                            />
                          )}
                          {env.isSecret && (
                            <Badge variant="warning" size="sm">secret</Badge>
                          )}
                          {env.isNew && (
                            <Badge variant="success" size="sm">new</Badge>
                          )}
                          {env.isModified && (
                            <Badge variant="info" size="sm">modified</Badge>
                          )}
                        </div>
                      </td>
                      <td className="px-6 py-2">
                        <div className="flex items-center gap-1 opacity-0 group-hover:opacity-100 transition-opacity">
                          <Button
                            size="sm"
                            variant="ghost"
                            icon={copiedKey === env.key ? <Check className="w-3.5 h-3.5 text-emerald-400" /> : <Copy className="w-3.5 h-3.5" />}
                            onClick={() => copyValue(env.key, env.value)}
                          />
                          {!readOnly && (
                            <Button
                              size="sm"
                              variant="ghost"
                              icon={<Trash2 className="w-3.5 h-3.5 text-red-400" />}
                              onClick={() => handleDelete(realIndex)}
                            />
                          )}
                        </div>
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          )}
        </div>
      </CardContent>

      {!readOnly && hasChanges && (
        <CardFooter className="px-6 pb-6 border-t border-slate-800">
          <div className="flex items-center gap-2 text-sm text-amber-400">
            <AlertTriangle className="w-4 h-4" />
            <span>Changes will restart the container</span>
          </div>
          <Button icon={<Save className="w-4 h-4" />} onClick={handleSave}>
            Save & Restart
          </Button>
        </CardFooter>
      )}
    </Card>
  );
}
