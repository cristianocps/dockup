const API_BASE = '/api/v1';

export interface Container {
  id: string;
  name: string;
  image: string;
  image_id: string;
  status: string;
  state: string;
  host: string;
  created: string;
  networks: string[];
  ports?: Port[];
  mounts?: Mount[];
  env?: string[];
  labels?: ContainerLabels;
  stack?: StackInfo;
}

export interface StackInfo {
  name: string;
  service: string;
  project_dir?: string;
  config_files?: string;
  type: 'compose' | 'swarm';
}

export interface LogLine {
  timestamp: string;
  line: string;
}

export interface Stack {
  name: string;
  type: 'compose' | 'swarm';
  containers: number;
  running: number;
  project_dir?: string;
  services: string[];
  managed: boolean;
  managed_id?: string;
}

export interface ManagedStack {
  id: string;
  name: string;
  description?: string;
  compose_file: string;
  env_vars?: Record<string, string>;
  project_dir?: string;
  status: 'pending' | 'deploying' | 'deployed' | 'stopped' | 'error';
  version: number;
  last_deployed?: string;
  created_at: string;
  updated_at: string;
  managed: boolean;
}

export interface CreateStackRequest {
  name: string;
  description?: string;
  compose_file: string;
  env_vars?: Record<string, string>;
  deploy?: boolean;
}

export interface UpdateStackRequest {
  name?: string;
  description?: string;
  compose_file?: string;
  env_vars?: Record<string, string>;
}

export interface StackActionResponse {
  message: string;
  stack: string;
  started?: number;
  stopped?: number;
  restarted?: number;
  failed?: number;
}

export interface ContainerLabels {
  enable: boolean;
  mode: 'auto' | 'notify' | 'manual';
  version_constraint: string;
  update_available?: boolean;
  registry?: string;
  windows?: UpdateWindow;
  health_check?: HealthCheck;
  hooks?: Hooks;
  rollback?: RollbackConfig;
  config?: {
    enable: boolean;
    mode: string;
  };
}

export interface UpdateWindow {
  days: string[];
  start: string;
  end: string;
  timezone: string;
}

export interface HealthCheck {
  type: 'none' | 'http' | 'tcp' | 'command';
  endpoint: string;
  timeout: number;
  interval: number;
  retries: number;
}

export interface Hooks {
  pre_update: string;
  post_update: string;
  pre_stop: string;
}

export interface RollbackConfig {
  enable: boolean;
  on_health_failure: boolean;
}

export interface Port {
  container_port: number;
  host_port: number;
  host_ip: string;
  protocol: string;
}

export interface Mount {
  type: string;
  source: string;
  destination: string;
  mode: string;
  rw: boolean;
}

export interface Stats {
  total_containers: number;
  updates_available: number;
  queued_items: number;
  successful_updates: number;
  failed_updates: number;
  rolled_back_updates: number;
  webhooks_total: number;
  webhooks_success: number;
  webhooks_failed: number;
}

export interface UpdateEvent {
  id: string;
  type: 'update_available' | 'update_started' | 'update_completed' | 'update_failed' | 'rollback_triggered' | 'scan_completed';
  timestamp: string;
  container?: {
    id: string;
    name: string;
    host: string;
  };
  image?: {
    current: string;
    new: string;
  };
  message?: string;
  status?: 'success' | 'failed' | 'pending';
}

export interface Image {
  id: string;
  repo_tags: string[];
  repo_digests: string[];
  created: string;
  size: number;
  containers_count?: number;
}

export interface Host {
  name: string;
  status: string;
  containers_count?: number;
}

export interface UpdateHistoryItem {
  id: string;
  container_id: string;
  container_name: string;
  host: string;
  host_name: string;
  old_image: string;
  new_image: string;
  status: 'completed' | 'failed' | 'rolled_back' | 'success';
  started_at: string;
  completed_at: string;
  created_at: string;
  duration_ms: number;
  duration: number;
  rolled_back: boolean;
  health_passed: boolean;
  error?: string;
}

export interface Webhook {
  id: string;
  name: string;
  url: string;
  events: string[];
  enabled: boolean;
  last_triggered?: string;
  last_status?: 'success' | 'failed';
}

export interface Registry {
  id: string;
  name: string;
  type: string;
  url: string;
  status: 'connected' | 'disconnected' | 'error';
  images_count: number;
}

async function fetchAPI<T>(endpoint: string, options?: RequestInit): Promise<T> {
  const response = await fetch(`${API_BASE}${endpoint}`, {
    headers: {
      'Content-Type': 'application/json',
    },
    ...options,
  });

  if (!response.ok) {
    throw new Error(`API Error: ${response.status} ${response.statusText}`);
  }

  return response.json();
}

export const api = {
  // Stats
  getStats: () => fetchAPI<Stats>('/stats'),

  // Containers
  getContainers: () => fetchAPI<Container[]>('/containers'),
  getAllContainers: () => fetchAPI<Container[]>('/containers?all=true'),
  getContainer: (id: string) => fetchAPI<Container>(`/containers/${id}`),
  updateContainer: (id: string) => fetchAPI<{ message: string }>(`/containers/${id}/update`, { method: 'POST' }),
  startContainer: (id: string) => fetchAPI<{ message: string }>(`/containers/${id}/start`, { method: 'POST' }),
  stopContainer: (id: string) => fetchAPI<{ message: string }>(`/containers/${id}/stop`, { method: 'POST' }),
  restartContainer: (id: string) => fetchAPI<{ message: string }>(`/containers/${id}/restart`, { method: 'POST' }),
  getContainerLogs: (id: string, tail = '100') => fetchAPI<LogLine[]>(`/containers/${id}/logs?tail=${tail}`),

  // Stacks
  getStacks: () => fetchAPI<Stack[]>('/stacks'),
  startStack: (name: string, type: string = 'compose') => 
    fetchAPI<StackActionResponse>(`/stacks/${encodeURIComponent(name)}/start?type=${type}`, { method: 'POST' }),
  stopStack: (name: string, type: string = 'compose') => 
    fetchAPI<StackActionResponse>(`/stacks/${encodeURIComponent(name)}/stop?type=${type}`, { method: 'POST' }),
  restartStack: (name: string, type: string = 'compose') => 
    fetchAPI<StackActionResponse>(`/stacks/${encodeURIComponent(name)}/restart?type=${type}`, { method: 'POST' }),

  // Managed Stacks
  getManagedStacks: () => fetchAPI<ManagedStack[]>('/managed-stacks'),
  getManagedStack: (id: string) => fetchAPI<ManagedStack>(`/managed-stacks/${id}`),
  createManagedStack: (data: CreateStackRequest) => 
    fetchAPI<ManagedStack>('/managed-stacks', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(data),
    }),
  updateManagedStack: (id: string, data: UpdateStackRequest) => 
    fetchAPI<ManagedStack>(`/managed-stacks/${id}`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(data),
    }),
  deleteManagedStack: (id: string, force = false) => 
    fetchAPI<{ message: string }>(`/managed-stacks/${id}?force=${force}`, { method: 'DELETE' }),
  deployManagedStack: (id: string) => 
    fetchAPI<{ message: string }>(`/managed-stacks/${id}/deploy`, { method: 'POST' }),
  
  // Images
  getImages: () => fetchAPI<Image[]>('/images'),
  deleteImage: (id: string) => fetchAPI<void>(`/images/${id}`, { method: 'DELETE' }),
  cleanupImages: () => fetchAPI<{ deleted: number }>('/images/cleanup', { method: 'POST' }),

  // Updates
  getUpdateHistory: () => fetchAPI<UpdateHistoryItem[]>('/updates/history'),
  getUpdateQueue: () => fetchAPI<UpdateEvent[]>('/updates/queue'),
  
  // Hosts
  getHosts: () => fetchAPI<Host[]>('/hosts'),
  getHost: (name: string) => fetchAPI<Host>(`/hosts/${name}`),

  // Webhooks
  getWebhooks: () => fetchAPI<Webhook[]>('/webhooks'),
  createWebhook: (data: Partial<Webhook>) => fetchAPI<Webhook>('/webhooks', { method: 'POST', body: JSON.stringify(data) }),
  updateWebhook: (id: string, data: Partial<Webhook>) => fetchAPI<Webhook>(`/webhooks/${id}`, { method: 'PUT', body: JSON.stringify(data) }),
  deleteWebhook: (id: string) => fetchAPI<void>(`/webhooks/${id}`, { method: 'DELETE' }),
  testWebhook: (id: string) => fetchAPI<{ success: boolean }>(`/webhooks/${id}/test`, { method: 'POST' }),

  // Registries
  getRegistries: () => fetchAPI<Registry[]>('/registries'),
  
  // Config
  getConfig: () => fetchAPI<Record<string, unknown>>('/config'),
  updateConfig: (data: Record<string, unknown>) => fetchAPI<void>('/config', { method: 'PUT', body: JSON.stringify(data) }),
};
