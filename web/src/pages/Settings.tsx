import { useState } from 'react';
import { 
  Save,
  RefreshCw,
  Server,
  Bell,
  Shield,
  Database,
  Clock
} from 'lucide-react';
import { Card, CardHeader, CardTitle, CardContent } from '../components/ui/Card';
import { Button } from '../components/ui/Button';
import { Input } from '../components/ui/Input';
import { Select } from '../components/ui/Select';
import { Tabs, TabsList, TabsTrigger, TabsContent } from '../components/ui/Tabs';
import { Badge } from '../components/ui/Badge';

export function Settings() {
  const [activeTab, setActiveTab] = useState('general');
  const [saving, setSaving] = useState(false);

  const handleSave = async () => {
    setSaving(true);
    await new Promise(resolve => setTimeout(resolve, 1000));
    setSaving(false);
  };

  return (
    <div className="space-y-6 animate-fade-in">
      {/* Header */}
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div>
          <h1 className="text-2xl lg:text-3xl font-bold text-white">Settings</h1>
          <p className="mt-1 text-slate-400">Configure Dockup system settings</p>
        </div>
        <Button icon={<Save className="w-4 h-4" />} loading={saving} onClick={handleSave}>
          Save Changes
        </Button>
      </div>

      {/* Tabs */}
      <Tabs value={activeTab} onValueChange={setActiveTab}>
        <TabsList>
          <TabsTrigger value="general">General</TabsTrigger>
          <TabsTrigger value="updates">Updates</TabsTrigger>
          <TabsTrigger value="notifications">Notifications</TabsTrigger>
          <TabsTrigger value="security">Security</TabsTrigger>
        </TabsList>

        <TabsContent value="general">
          <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
            {/* Scan Settings */}
            <Card>
              <CardHeader>
                <CardTitle className="flex items-center gap-2">
                  <RefreshCw className="w-5 h-5 text-cyan-400" />
                  Scan Settings
                </CardTitle>
              </CardHeader>
              <CardContent>
                <div className="space-y-4">
                  <div>
                    <label className="block text-sm font-medium text-slate-300 mb-2">
                      Scan Interval
                    </label>
                    <Select defaultValue="1h">
                      <option value="15m">Every 15 minutes</option>
                      <option value="30m">Every 30 minutes</option>
                      <option value="1h">Every hour</option>
                      <option value="6h">Every 6 hours</option>
                      <option value="24h">Every 24 hours</option>
                    </Select>
                    <p className="text-xs text-slate-500 mt-1">
                      How often to check for new image versions
                    </p>
                  </div>
                  <div>
                    <label className="block text-sm font-medium text-slate-300 mb-2">
                      Label Prefix
                    </label>
                    <Input defaultValue="docker.auto-update" />
                    <p className="text-xs text-slate-500 mt-1">
                      Docker label prefix for container configuration
                    </p>
                  </div>
                </div>
              </CardContent>
            </Card>

            {/* Cleanup Settings */}
            <Card>
              <CardHeader>
                <CardTitle className="flex items-center gap-2">
                  <Database className="w-5 h-5 text-purple-400" />
                  Cleanup Settings
                </CardTitle>
              </CardHeader>
              <CardContent>
                <div className="space-y-4">
                  <div className="flex items-center justify-between">
                    <div>
                      <p className="text-sm font-medium text-white">Auto-cleanup old images</p>
                      <p className="text-xs text-slate-500">Remove unused images after updates</p>
                    </div>
                    <ToggleSwitch defaultChecked />
                  </div>
                  <div className="flex items-center justify-between">
                    <div>
                      <p className="text-sm font-medium text-white">Keep last N images</p>
                      <p className="text-xs text-slate-500">Number of old images to retain</p>
                    </div>
                    <Input type="number" defaultValue="2" className="w-20" />
                  </div>
                  <div className="flex items-center justify-between">
                    <div>
                      <p className="text-sm font-medium text-white">Cleanup schedule</p>
                      <p className="text-xs text-slate-500">When to run cleanup</p>
                    </div>
                    <Select defaultValue="daily" className="w-32">
                      <option value="immediate">Immediate</option>
                      <option value="daily">Daily</option>
                      <option value="weekly">Weekly</option>
                    </Select>
                  </div>
                </div>
              </CardContent>
            </Card>

            {/* Docker Hosts */}
            <Card className="lg:col-span-2">
              <CardHeader>
                <CardTitle className="flex items-center gap-2">
                  <Server className="w-5 h-5 text-emerald-400" />
                  Docker Hosts
                </CardTitle>
                <Button size="sm" variant="secondary">Add Host</Button>
              </CardHeader>
              <CardContent>
                <div className="space-y-3">
                  <div className="flex items-center justify-between p-4 bg-slate-800/50 rounded-lg border border-slate-700/50">
                    <div className="flex items-center gap-4">
                      <div className="w-10 h-10 rounded-lg bg-emerald-500/20 flex items-center justify-center">
                        <Server className="w-5 h-5 text-emerald-400" />
                      </div>
                      <div>
                        <p className="font-medium text-white">local</p>
                        <p className="text-sm text-slate-400">/var/run/docker.sock</p>
                      </div>
                    </div>
                    <div className="flex items-center gap-3">
                      <Badge variant="success">Connected</Badge>
                      <Button size="sm" variant="ghost">Edit</Button>
                    </div>
                  </div>
                </div>
              </CardContent>
            </Card>
          </div>
        </TabsContent>

        <TabsContent value="updates">
          <Card>
            <CardHeader>
              <CardTitle className="flex items-center gap-2">
                <Clock className="w-5 h-5 text-amber-400" />
                Default Update Policy
              </CardTitle>
            </CardHeader>
            <CardContent>
              <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
                <div>
                  <label className="block text-sm font-medium text-slate-300 mb-2">
                    Default Update Mode
                  </label>
                  <Select defaultValue="notify">
                    <option value="auto">Auto - Update automatically</option>
                    <option value="notify">Notify - Send notification only</option>
                    <option value="manual">Manual - No automatic action</option>
                  </Select>
                </div>
                <div>
                  <label className="block text-sm font-medium text-slate-300 mb-2">
                    Version Constraint
                  </label>
                  <Select defaultValue="latest">
                    <option value="latest">Latest - Any new version</option>
                    <option value="patch">Patch - Only patch updates (x.y.Z)</option>
                    <option value="minor">Minor - Patch and minor (x.Y.z)</option>
                  </Select>
                </div>
                <div className="flex items-center justify-between md:col-span-2 p-4 bg-slate-800/50 rounded-lg">
                  <div>
                    <p className="text-sm font-medium text-white">Enable rollback on failure</p>
                    <p className="text-xs text-slate-500">Automatically rollback if health check fails</p>
                  </div>
                  <ToggleSwitch defaultChecked />
                </div>
                <div className="flex items-center justify-between md:col-span-2 p-4 bg-slate-800/50 rounded-lg">
                  <div>
                    <p className="text-sm font-medium text-white">Wait for health check</p>
                    <p className="text-xs text-slate-500">Wait for container to pass health check after update</p>
                  </div>
                  <ToggleSwitch defaultChecked />
                </div>
              </div>
            </CardContent>
          </Card>
        </TabsContent>

        <TabsContent value="notifications">
          <Card>
            <CardHeader>
              <CardTitle className="flex items-center gap-2">
                <Bell className="w-5 h-5 text-cyan-400" />
                Notification Preferences
              </CardTitle>
            </CardHeader>
            <CardContent>
              <div className="space-y-4">
                {[
                  { event: 'Update Available', description: 'When a new image version is detected' },
                  { event: 'Update Completed', description: 'When an update finishes successfully' },
                  { event: 'Update Failed', description: 'When an update fails' },
                  { event: 'Rollback Triggered', description: 'When an automatic rollback occurs' },
                  { event: 'Daily Summary', description: 'Daily digest of update activity' },
                ].map((item) => (
                  <div key={item.event} className="flex items-center justify-between p-4 bg-slate-800/50 rounded-lg">
                    <div>
                      <p className="text-sm font-medium text-white">{item.event}</p>
                      <p className="text-xs text-slate-500">{item.description}</p>
                    </div>
                    <ToggleSwitch defaultChecked={item.event !== 'Daily Summary'} />
                  </div>
                ))}
              </div>
            </CardContent>
          </Card>
        </TabsContent>

        <TabsContent value="security">
          <Card>
            <CardHeader>
              <CardTitle className="flex items-center gap-2">
                <Shield className="w-5 h-5 text-red-400" />
                Security Settings
              </CardTitle>
            </CardHeader>
            <CardContent>
              <div className="space-y-6">
                <div>
                  <label className="block text-sm font-medium text-slate-300 mb-2">
                    API Authentication
                  </label>
                  <Select defaultValue="none">
                    <option value="none">None (localhost only)</option>
                    <option value="basic">Basic Auth</option>
                    <option value="token">API Token</option>
                  </Select>
                  <p className="text-xs text-slate-500 mt-1">
                    Authentication method for API access
                  </p>
                </div>
                <div className="flex items-center justify-between p-4 bg-slate-800/50 rounded-lg">
                  <div>
                    <p className="text-sm font-medium text-white">Sign webhook payloads</p>
                    <p className="text-xs text-slate-500">Add HMAC signature to outgoing webhooks</p>
                  </div>
                  <ToggleSwitch defaultChecked />
                </div>
                <div className="flex items-center justify-between p-4 bg-slate-800/50 rounded-lg">
                  <div>
                    <p className="text-sm font-medium text-white">Verify TLS certificates</p>
                    <p className="text-xs text-slate-500">Validate SSL certificates for registries</p>
                  </div>
                  <ToggleSwitch defaultChecked />
                </div>
              </div>
            </CardContent>
          </Card>
        </TabsContent>
      </Tabs>
    </div>
  );
}

// Simple Toggle Switch Component
function ToggleSwitch({ defaultChecked = false }: { defaultChecked?: boolean }) {
  const [checked, setChecked] = useState(defaultChecked);

  return (
    <button
      type="button"
      onClick={() => setChecked(!checked)}
      className={`relative inline-flex h-6 w-11 shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 focus:outline-none focus:ring-2 focus:ring-cyan-500 focus:ring-offset-2 focus:ring-offset-slate-900 ${
        checked ? 'bg-cyan-500' : 'bg-slate-600'
      }`}
    >
      <span
        className={`pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow-lg ring-0 transition duration-200 ${
          checked ? 'translate-x-5' : 'translate-x-0'
        }`}
      />
    </button>
  );
}
