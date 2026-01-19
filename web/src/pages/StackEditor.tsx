import { useState, useEffect, useRef } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { 
  ArrowLeft,
  Save,
  Rocket,
  FileCode,
  Settings2,
  Plus,
  Trash2,
  Upload,
  Download,
  Eye,
  EyeOff,
  Copy,
  Check,
  AlertTriangle,
  Code,
  List,
  FileText
} from 'lucide-react';
import { api, CreateStackRequest, UpdateStackRequest } from '../services/api';
import { Card, CardHeader, CardTitle, CardContent } from '../components/ui/Card';
import { Button } from '../components/ui/Button';
import { Input } from '../components/ui/Input';
import { Badge } from '../components/ui/Badge';
import { CodeEditor } from '../components/CodeEditor';
import clsx from 'clsx';

type EnvMode = 'form' | 'advanced';

interface EnvVar {
  key: string;
  value: string;
  isSecret: boolean;
}

export function StackEditor() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const isEditing = !!id;
  const fileInputRef = useRef<HTMLInputElement>(null);

  // Form state
  const [name, setName] = useState('');
  const [description, setDescription] = useState('');
  const [composeFile, setComposeFile] = useState(DEFAULT_COMPOSE);
  const [envVars, setEnvVars] = useState<EnvVar[]>([]);
  const [envMode, setEnvMode] = useState<EnvMode>('form');
  const [rawEnv, setRawEnv] = useState('');
  const [showSecrets, setShowSecrets] = useState(false);
  const [hasChanges, setHasChanges] = useState(false);
  const [copiedKey, setCopiedKey] = useState<string | null>(null);

  // Fetch existing stack if editing
  const { data: existingStack, isLoading } = useQuery({
    queryKey: ['managedStack', id],
    queryFn: () => api.getManagedStack(id!),
    enabled: isEditing,
  });

  // Load existing stack data
  useEffect(() => {
    if (existingStack) {
      setName(existingStack.name);
      setDescription(existingStack.description || '');
      setComposeFile(existingStack.compose_file);
      
      // Convert env vars object to array
      const envArray: EnvVar[] = Object.entries(existingStack.env_vars || {}).map(([key, value]) => ({
        key,
        value,
        isSecret: isSecretKey(key),
      }));
      setEnvVars(envArray);
      setRawEnv(envArrayToRaw(envArray));
    }
  }, [existingStack]);

  // Track changes
  useEffect(() => {
    if (isEditing && existingStack) {
      const currentEnvObj = envVarsToObject(envVars);
      const changed = 
        name !== existingStack.name ||
        description !== (existingStack.description || '') ||
        composeFile !== existingStack.compose_file ||
        JSON.stringify(currentEnvObj) !== JSON.stringify(existingStack.env_vars || {});
      setHasChanges(changed);
    } else {
      setHasChanges(name !== '' || composeFile !== DEFAULT_COMPOSE || envVars.length > 0);
    }
  }, [name, description, composeFile, envVars, existingStack, isEditing]);

  // Create mutation
  const createMutation = useMutation({
    mutationFn: (data: CreateStackRequest) => api.createManagedStack(data),
    onSuccess: (stack) => {
      queryClient.invalidateQueries({ queryKey: ['managedStacks'] });
      navigate(`/stacks/${stack.id}`);
    },
  });

  // Update mutation
  const updateMutation = useMutation({
    mutationFn: (data: UpdateStackRequest) => api.updateManagedStack(id!, data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['managedStacks'] });
      queryClient.invalidateQueries({ queryKey: ['managedStack', id] });
      setHasChanges(false);
    },
  });

  // Deploy mutation
  const deployMutation = useMutation({
    mutationFn: () => api.deployManagedStack(id!),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['managedStacks'] });
      queryClient.invalidateQueries({ queryKey: ['managedStack', id] });
    },
  });

  const handleSave = () => {
    const envObj = envVarsToObject(envVars);
    
    if (isEditing) {
      updateMutation.mutate({
        name,
        description,
        compose_file: composeFile,
        env_vars: envObj,
      });
    } else {
      createMutation.mutate({
        name,
        description,
        compose_file: composeFile,
        env_vars: Object.keys(envObj).length > 0 ? envObj : undefined,
        deploy: false,
      });
    }
  };

  const handleSaveAndDeploy = async () => {
    const envObj = envVarsToObject(envVars);
    
    if (isEditing) {
      await updateMutation.mutateAsync({
        name,
        description,
        compose_file: composeFile,
        env_vars: envObj,
      });
      deployMutation.mutate();
    } else {
      createMutation.mutate({
        name,
        description,
        compose_file: composeFile,
        env_vars: Object.keys(envObj).length > 0 ? envObj : undefined,
        deploy: true,
      });
    }
  };

  // Environment variable handlers
  const addEnvVar = () => {
    setEnvVars([...envVars, { key: '', value: '', isSecret: false }]);
  };

  const updateEnvVar = (index: number, field: keyof EnvVar, value: string | boolean) => {
    const updated = [...envVars];
    updated[index] = { ...updated[index], [field]: value };
    if (field === 'key') {
      updated[index].isSecret = isSecretKey(value as string);
    }
    setEnvVars(updated);
  };

  const removeEnvVar = (index: number) => {
    setEnvVars(envVars.filter((_, i) => i !== index));
  };

  const handleEnvModeSwitch = (mode: EnvMode) => {
    if (mode === 'advanced') {
      setRawEnv(envArrayToRaw(envVars));
    } else {
      setEnvVars(rawToEnvArray(rawEnv));
    }
    setEnvMode(mode);
  };

  const handleFileUpload = (event: React.ChangeEvent<HTMLInputElement>) => {
    const file = event.target.files?.[0];
    if (!file) return;

    const reader = new FileReader();
    reader.onload = (e) => {
      const content = e.target?.result as string;
      const parsed = rawToEnvArray(content);
      setEnvVars(parsed);
      setRawEnv(content);
    };
    reader.readAsText(file);
    
    // Reset input
    if (fileInputRef.current) {
      fileInputRef.current.value = '';
    }
  };

  const downloadEnvFile = () => {
    const content = envArrayToRaw(envVars);
    const blob = new Blob([content], { type: 'text/plain' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = `${name || 'stack'}.env`;
    a.click();
    URL.revokeObjectURL(url);
  };

  const copyValue = (key: string, value: string) => {
    navigator.clipboard.writeText(value);
    setCopiedKey(key);
    setTimeout(() => setCopiedKey(null), 2000);
  };

  if (isLoading) {
    return (
      <div className="flex items-center justify-center h-64">
        <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-cyan-400" />
      </div>
    );
  }

  const isSaving = createMutation.isPending || updateMutation.isPending;
  const isDeploying = deployMutation.isPending;

  return (
    <div className="min-h-screen animate-fade-in">
      {/* Header */}
      <div className="sticky top-0 z-20 bg-slate-950/95 backdrop-blur-sm border-b border-slate-800 -mx-4 lg:-mx-6 px-4 lg:px-6 py-4 mb-6">
        <div className="flex items-center justify-between">
          <div className="flex items-center gap-4">
            <button
              onClick={() => navigate('/stacks')}
              className="p-2 text-slate-400 hover:text-white hover:bg-slate-800 rounded-lg transition-colors"
            >
              <ArrowLeft className="w-5 h-5" />
            </button>
            <div>
              <h1 className="text-xl font-bold text-white">
                {isEditing ? `Edit Stack: ${existingStack?.name}` : 'Create New Stack'}
              </h1>
              <div className="flex items-center gap-2 mt-0.5">
                {isEditing && existingStack && (
                  <>
                    <Badge variant={existingStack.status === 'deployed' ? 'success' : 'warning'}>
                      {existingStack.status}
                    </Badge>
                    <span className="text-xs text-slate-500">Version {existingStack.version}</span>
                  </>
                )}
                {hasChanges && (
                  <Badge variant="warning">Unsaved changes</Badge>
                )}
              </div>
            </div>
          </div>
          <div className="flex items-center gap-2">
            <Button
              variant="secondary"
              icon={<Save className="w-4 h-4" />}
              onClick={handleSave}
              loading={isSaving}
              disabled={!name || !composeFile}
            >
              Save
            </Button>
            <Button
              icon={<Rocket className="w-4 h-4" />}
              onClick={handleSaveAndDeploy}
              loading={isDeploying}
              disabled={!name || !composeFile}
            >
              {isEditing ? 'Save & Deploy' : 'Create & Deploy'}
            </Button>
          </div>
        </div>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        {/* Left Column - Stack Info & Compose */}
        <div className="lg:col-span-2 space-y-6">
          {/* Basic Info */}
          <Card>
            <CardHeader>
              <CardTitle className="flex items-center gap-2">
                <FileCode className="w-5 h-5 text-cyan-400" />
                Stack Information
              </CardTitle>
            </CardHeader>
            <CardContent className="space-y-4">
              <div>
                <label className="block text-sm font-medium text-slate-300 mb-2">
                  Stack Name <span className="text-red-400">*</span>
                </label>
                <Input
                  placeholder="my-awesome-stack"
                  value={name}
                  onChange={(e) => setName(e.target.value)}
                  disabled={isEditing}
                />
                {isEditing && (
                  <p className="text-xs text-slate-500 mt-1">Stack name cannot be changed after creation</p>
                )}
              </div>
              <div>
                <label className="block text-sm font-medium text-slate-300 mb-2">
                  Description
                </label>
                <Input
                  placeholder="What does this stack do?"
                  value={description}
                  onChange={(e) => setDescription(e.target.value)}
                />
              </div>
            </CardContent>
          </Card>

          {/* Compose Editor */}
          <Card padding="none">
            <div className="flex items-center justify-between px-6 py-4 border-b border-slate-800">
              <div className="flex items-center gap-2">
                <FileText className="w-5 h-5 text-purple-400" />
                <h3 className="font-semibold text-white">Docker Compose</h3>
              </div>
              <div className="flex items-center gap-2 text-xs text-slate-500">
                <span>docker-compose.yml</span>
                <Badge variant="default" size="sm">{composeFile.split('\n').length} lines</Badge>
              </div>
            </div>
            <CodeEditor
              value={composeFile}
              onChange={setComposeFile}
              language="yaml"
              height="400px"
              placeholder="version: '3.8'..."
            />
          </Card>
        </div>

        {/* Right Column - Environment Variables */}
        <div className="space-y-6">
          <Card padding="none">
            <div className="flex items-center justify-between px-6 py-4 border-b border-slate-800">
              <div className="flex items-center gap-2">
                <Settings2 className="w-5 h-5 text-amber-400" />
                <h3 className="font-semibold text-white">Environment Variables</h3>
                <Badge variant="default">{envVars.length}</Badge>
              </div>
            </div>

            {/* Mode Tabs & Actions */}
            <div className="px-4 py-3 border-b border-slate-800 flex items-center justify-between">
              <div className="flex gap-1 bg-slate-800/50 p-1 rounded-lg">
                <button
                  onClick={() => handleEnvModeSwitch('form')}
                  className={clsx(
                    'flex items-center gap-1.5 px-3 py-1.5 rounded-md text-sm font-medium transition-colors',
                    envMode === 'form'
                      ? 'bg-slate-700 text-white'
                      : 'text-slate-400 hover:text-white'
                  )}
                >
                  <List className="w-4 h-4" />
                  Form
                </button>
                <button
                  onClick={() => handleEnvModeSwitch('advanced')}
                  className={clsx(
                    'flex items-center gap-1.5 px-3 py-1.5 rounded-md text-sm font-medium transition-colors',
                    envMode === 'advanced'
                      ? 'bg-slate-700 text-white'
                      : 'text-slate-400 hover:text-white'
                  )}
                >
                  <Code className="w-4 h-4" />
                  Advanced
                </button>
              </div>

              <div className="flex items-center gap-1">
                <input
                  ref={fileInputRef}
                  type="file"
                  accept=".env,.txt"
                  onChange={handleFileUpload}
                  className="hidden"
                />
                <Button
                  size="sm"
                  variant="ghost"
                  icon={<Upload className="w-4 h-4" />}
                  onClick={() => fileInputRef.current?.click()}
                  title="Load from .env file"
                />
                <Button
                  size="sm"
                  variant="ghost"
                  icon={<Download className="w-4 h-4" />}
                  onClick={downloadEnvFile}
                  disabled={envVars.length === 0}
                  title="Download as .env file"
                />
                <Button
                  size="sm"
                  variant="ghost"
                  icon={showSecrets ? <EyeOff className="w-4 h-4" /> : <Eye className="w-4 h-4" />}
                  onClick={() => setShowSecrets(!showSecrets)}
                  title={showSecrets ? 'Hide secrets' : 'Show secrets'}
                />
              </div>
            </div>

            {/* Form Mode */}
            {envMode === 'form' && (
              <div className="p-4 space-y-3 max-h-[500px] overflow-y-auto">
                {envVars.length === 0 ? (
                  <div className="text-center py-8 text-slate-500">
                    <Settings2 className="w-8 h-8 mx-auto mb-2 opacity-50" />
                    <p className="text-sm">No environment variables</p>
                    <p className="text-xs mt-1">Click "Add Variable" or load from a .env file</p>
                  </div>
                ) : (
                  envVars.map((env, index) => (
                    <div
                      key={index}
                      className="group flex items-start gap-2 p-3 bg-slate-800/30 rounded-lg border border-slate-800 hover:border-slate-700 transition-colors"
                    >
                      <div className="flex-1 space-y-2">
                        <input
                          type="text"
                          value={env.key}
                          onChange={(e) => updateEnvVar(index, 'key', e.target.value)}
                          placeholder="KEY"
                          className="w-full bg-transparent text-cyan-400 font-mono text-sm focus:outline-none placeholder-slate-600"
                        />
                        <div className="flex items-center gap-2">
                          <input
                            type={env.isSecret && !showSecrets ? 'password' : 'text'}
                            value={env.value}
                            onChange={(e) => updateEnvVar(index, 'value', e.target.value)}
                            placeholder="value"
                            className="flex-1 bg-transparent text-white font-mono text-sm focus:outline-none placeholder-slate-600"
                          />
                          {env.isSecret && (
                            <Badge variant="warning" size="sm">secret</Badge>
                          )}
                        </div>
                      </div>
                      <div className="flex items-center gap-1 opacity-0 group-hover:opacity-100 transition-opacity">
                        <button
                          onClick={() => copyValue(env.key, env.value)}
                          className="p-1.5 text-slate-400 hover:text-white rounded transition-colors"
                          title="Copy value"
                        >
                          {copiedKey === env.key ? (
                            <Check className="w-4 h-4 text-emerald-400" />
                          ) : (
                            <Copy className="w-4 h-4" />
                          )}
                        </button>
                        <button
                          onClick={() => removeEnvVar(index)}
                          className="p-1.5 text-slate-400 hover:text-red-400 rounded transition-colors"
                          title="Remove"
                        >
                          <Trash2 className="w-4 h-4" />
                        </button>
                      </div>
                    </div>
                  ))
                )}

                <Button
                  variant="secondary"
                  size="sm"
                  icon={<Plus className="w-4 h-4" />}
                  onClick={addEnvVar}
                  className="w-full"
                >
                  Add Variable
                </Button>
              </div>
            )}

            {/* Advanced Mode */}
            {envMode === 'advanced' && (
              <div className="relative">
                <CodeEditor
                  value={rawEnv}
                  onChange={setRawEnv}
                  onBlur={() => setEnvVars(rawToEnvArray(rawEnv))}
                  language="env"
                  height="500px"
                  placeholder="# Environment variables
KEY=value
DATABASE_URL=postgres://...
SECRET_KEY=your-secret"
                />
                <div className="absolute bottom-2 right-4 z-10 px-2 py-0.5 bg-slate-900/80 rounded text-xs text-slate-500">
                  {rawEnv.split('\n').filter(l => l.trim() && !l.startsWith('#')).length} variables
                </div>
              </div>
            )}
          </Card>

          {/* Tips */}
          <Card className="bg-slate-900/50">
            <div className="flex items-start gap-3">
              <AlertTriangle className="w-5 h-5 text-amber-400 shrink-0 mt-0.5" />
              <div className="text-sm text-slate-400">
                <p className="font-medium text-slate-300 mb-1">Tips</p>
                <ul className="space-y-1 text-xs">
                  <li>• Variables with "secret", "password", "key", or "token" in the name are marked as sensitive</li>
                  <li>• Use the .env file format: KEY=value</li>
                  <li>• Comments starting with # are ignored</li>
                </ul>
              </div>
            </div>
          </Card>
        </div>
      </div>
    </div>
  );
}

// Helper functions
const DEFAULT_COMPOSE = `version: '3.8'

services:
  app:
    image: nginx:alpine
    ports:
      - "80:80"
    environment:
      - NODE_ENV=production
`;

function isSecretKey(key: string): boolean {
  const secretPatterns = /password|secret|key|token|api_key|auth|credential|private/i;
  return secretPatterns.test(key);
}

function envVarsToObject(envVars: EnvVar[]): Record<string, string> {
  const obj: Record<string, string> = {};
  envVars.forEach(env => {
    if (env.key.trim()) {
      obj[env.key.trim()] = env.value;
    }
  });
  return obj;
}

function envArrayToRaw(envVars: EnvVar[]): string {
  return envVars
    .filter(env => env.key.trim())
    .map(env => `${env.key}=${env.value}`)
    .join('\n');
}

function rawToEnvArray(raw: string): EnvVar[] {
  return raw
    .split('\n')
    .filter(line => line.trim() && !line.startsWith('#'))
    .map(line => {
      const eqIndex = line.indexOf('=');
      if (eqIndex === -1) return null;
      const key = line.substring(0, eqIndex).trim();
      const value = line.substring(eqIndex + 1);
      return {
        key,
        value,
        isSecret: isSecretKey(key),
      };
    })
    .filter((env): env is EnvVar => env !== null);
}
