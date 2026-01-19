import { useState } from 'react';
import { 
  Bell, 
  Plus, 
  CheckCircle,
  XCircle,
  Send,
  Edit2,
  Trash2,
  Eye,
  EyeOff
} from 'lucide-react';
import { Card } from '../components/ui/Card';
import { Button } from '../components/ui/Button';
import { Badge } from '../components/ui/Badge';
import { Modal } from '../components/ui/Modal';
import { Input } from '../components/ui/Input';
import { Select } from '../components/ui/Select';
import { Tabs, TabsList, TabsTrigger, TabsContent } from '../components/ui/Tabs';
import { formatDistanceToNow } from 'date-fns';

const EVENT_TYPES = [
  { id: 'update_available', name: 'Update Available', description: 'When a new image version is detected' },
  { id: 'update_started', name: 'Update Started', description: 'When an update process begins' },
  { id: 'update_completed', name: 'Update Completed', description: 'When an update finishes successfully' },
  { id: 'update_failed', name: 'Update Failed', description: 'When an update fails' },
  { id: 'rollback_triggered', name: 'Rollback Triggered', description: 'When an automatic rollback occurs' },
  { id: 'health_check_failed', name: 'Health Check Failed', description: 'When a container health check fails' },
];

export function Webhooks() {
  const [showCreateModal, setShowCreateModal] = useState(false);
  const [showTestModal, setShowTestModal] = useState(false);
  const [activeTab, setActiveTab] = useState('webhooks');
  const [selectedWebhook, setSelectedWebhook] = useState<any>(null);
  const [showSecret, setShowSecret] = useState(false);

  // Mock webhooks data
  const webhooks = [
    {
      id: '1',
      name: 'Slack - #devops',
      url: 'https://hooks.slack.com/services/xxx/yyy/zzz',
      events: ['update_completed', 'update_failed', 'rollback_triggered'],
      enabled: true,
      lastTriggered: new Date(Date.now() - 5 * 60 * 1000),
      lastStatus: 'success',
      secret: 'whsec_abc123...',
    },
    {
      id: '2',
      name: 'PagerDuty',
      url: 'https://events.pagerduty.com/v2/enqueue',
      events: ['update_failed'],
      enabled: true,
      lastTriggered: new Date(Date.now() - 2 * 60 * 60 * 1000),
      lastStatus: 'success',
      secret: 'whsec_def456...',
    },
    {
      id: '3',
      name: 'Custom Webhook',
      url: 'https://example.com/webhooks/dockup',
      events: ['update_available', 'update_completed'],
      enabled: false,
      lastTriggered: null,
      lastStatus: null,
      secret: null,
    },
  ];

  // Mock delivery logs
  const deliveryLogs = [
    { id: '1', webhook: 'Slack - #devops', event: 'update_completed', time: new Date(Date.now() - 5 * 60 * 1000), status: 'success', responseCode: 200 },
    { id: '2', webhook: 'Slack - #devops', event: 'update_started', time: new Date(Date.now() - 6 * 60 * 1000), status: 'success', responseCode: 200 },
    { id: '3', webhook: 'PagerDuty', event: 'update_failed', time: new Date(Date.now() - 2 * 60 * 60 * 1000), status: 'success', responseCode: 202 },
    { id: '4', webhook: 'Custom Webhook', event: 'update_available', time: new Date(Date.now() - 24 * 60 * 60 * 1000), status: 'failed', responseCode: 500, error: 'Connection refused' },
  ];

  const handleTest = (webhook: any) => {
    setSelectedWebhook(webhook);
    setShowTestModal(true);
  };

  return (
    <div className="space-y-6 animate-fade-in">
      {/* Header */}
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div>
          <h1 className="text-2xl lg:text-3xl font-bold text-white">Webhooks</h1>
          <p className="mt-1 text-slate-400">Configure notification channels and webhooks</p>
        </div>
        <Button icon={<Plus className="w-4 h-4" />} onClick={() => setShowCreateModal(true)}>
          Add Webhook
        </Button>
      </div>

      {/* Tabs */}
      <Tabs value={activeTab} onValueChange={setActiveTab}>
        <TabsList>
          <TabsTrigger value="webhooks">Webhooks</TabsTrigger>
          <TabsTrigger value="logs">Delivery Logs</TabsTrigger>
        </TabsList>

        <TabsContent value="webhooks">
          <div className="space-y-4">
            {webhooks.map((webhook) => (
              <Card key={webhook.id} className={!webhook.enabled ? 'opacity-60' : ''}>
                <div className="flex items-start justify-between">
                  <div className="flex items-start gap-4">
                    <div className={`p-3 rounded-xl ${webhook.enabled ? 'bg-cyan-500/10 border border-cyan-500/20' : 'bg-slate-800'}`}>
                      <Bell className={`w-5 h-5 ${webhook.enabled ? 'text-cyan-400' : 'text-slate-500'}`} />
                    </div>
                    <div>
                      <div className="flex items-center gap-3">
                        <h3 className="font-semibold text-white">{webhook.name}</h3>
                        {!webhook.enabled && <Badge variant="default">Disabled</Badge>}
                        {webhook.lastStatus === 'success' && (
                          <Badge variant="success" size="sm">
                            <CheckCircle className="w-3 h-3 mr-1" />
                            Connected
                          </Badge>
                        )}
                        {webhook.lastStatus === 'failed' && (
                          <Badge variant="danger" size="sm">
                            <XCircle className="w-3 h-3 mr-1" />
                            Failed
                          </Badge>
                        )}
                      </div>
                      <p className="text-sm text-slate-400 mt-1 font-mono truncate max-w-lg">
                        {webhook.url}
                      </p>
                      
                      {/* Events */}
                      <div className="flex flex-wrap gap-2 mt-3">
                        {webhook.events.map((event) => (
                          <Badge key={event} variant="info" size="sm">
                            {event.replace(/_/g, ' ')}
                          </Badge>
                        ))}
                      </div>

                      {/* Last triggered */}
                      {webhook.lastTriggered && (
                        <p className="text-xs text-slate-500 mt-3">
                          Last triggered {formatDistanceToNow(webhook.lastTriggered, { addSuffix: true })}
                        </p>
                      )}
                    </div>
                  </div>

                  <div className="flex items-center gap-2">
                    <Button size="sm" variant="secondary" onClick={() => handleTest(webhook)}>
                      <Send className="w-4 h-4 mr-1" />
                      Test
                    </Button>
                    <Button size="sm" variant="ghost" icon={<Edit2 className="w-4 h-4" />} />
                    <Button size="sm" variant="ghost" icon={<Trash2 className="w-4 h-4 text-red-400" />} />
                  </div>
                </div>
              </Card>
            ))}
          </div>
        </TabsContent>

        <TabsContent value="logs">
          <Card padding="none">
            <div className="overflow-x-auto">
              <table className="w-full">
                <thead>
                  <tr className="border-b border-slate-800">
                    <th className="text-left px-6 py-4 text-sm font-medium text-slate-400">Time</th>
                    <th className="text-left px-6 py-4 text-sm font-medium text-slate-400">Webhook</th>
                    <th className="text-left px-6 py-4 text-sm font-medium text-slate-400">Event</th>
                    <th className="text-left px-6 py-4 text-sm font-medium text-slate-400">Status</th>
                    <th className="text-left px-6 py-4 text-sm font-medium text-slate-400">Response</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-slate-800">
                  {deliveryLogs.map((log) => (
                    <tr key={log.id} className="hover:bg-slate-800/50 transition-colors">
                      <td className="px-6 py-4 text-sm text-slate-400">
                        {formatDistanceToNow(log.time, { addSuffix: true })}
                      </td>
                      <td className="px-6 py-4 text-sm text-white">{log.webhook}</td>
                      <td className="px-6 py-4">
                        <Badge variant="info" size="sm">{log.event.replace(/_/g, ' ')}</Badge>
                      </td>
                      <td className="px-6 py-4">
                        <Badge variant={log.status === 'success' ? 'success' : 'danger'}>
                          {log.status}
                        </Badge>
                      </td>
                      <td className="px-6 py-4 text-sm">
                        {log.status === 'success' ? (
                          <span className="text-slate-400">HTTP {log.responseCode}</span>
                        ) : (
                          <span className="text-red-400">{log.error}</span>
                        )}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </Card>
        </TabsContent>
      </Tabs>

      {/* Create Webhook Modal */}
      <Modal
        isOpen={showCreateModal}
        onClose={() => setShowCreateModal(false)}
        title="Add Webhook"
        size="lg"
      >
        <div className="space-y-4">
          <div>
            <label className="block text-sm font-medium text-slate-300 mb-2">Name</label>
            <Input placeholder="e.g., Slack Notifications" />
          </div>
          <div>
            <label className="block text-sm font-medium text-slate-300 mb-2">URL</label>
            <Input placeholder="https://..." />
          </div>
          <div>
            <label className="block text-sm font-medium text-slate-300 mb-2">Events</label>
            <div className="space-y-2 max-h-48 overflow-y-auto">
              {EVENT_TYPES.map((event) => (
                <label key={event.id} className="flex items-start gap-3 p-3 bg-slate-800/50 rounded-lg cursor-pointer hover:bg-slate-800">
                  <input type="checkbox" className="mt-1 rounded border-slate-600 bg-slate-700 text-cyan-500" />
                  <div>
                    <p className="text-sm font-medium text-white">{event.name}</p>
                    <p className="text-xs text-slate-500">{event.description}</p>
                  </div>
                </label>
              ))}
            </div>
          </div>
          <div>
            <label className="block text-sm font-medium text-slate-300 mb-2">
              Secret Key (optional)
            </label>
            <div className="flex gap-2">
              <Input 
                type={showSecret ? 'text' : 'password'} 
                placeholder="Used for HMAC signature verification" 
              />
              <Button 
                variant="ghost" 
                icon={showSecret ? <EyeOff className="w-4 h-4" /> : <Eye className="w-4 h-4" />}
                onClick={() => setShowSecret(!showSecret)}
              />
            </div>
          </div>
          <div className="flex justify-end gap-3 pt-4">
            <Button variant="ghost" onClick={() => setShowCreateModal(false)}>Cancel</Button>
            <Button>Create Webhook</Button>
          </div>
        </div>
      </Modal>

      {/* Test Webhook Modal */}
      <Modal
        isOpen={showTestModal}
        onClose={() => setShowTestModal(false)}
        title="Test Webhook"
        size="md"
      >
        {selectedWebhook && (
          <div className="space-y-4">
            <div className="p-4 bg-slate-800/50 rounded-lg">
              <p className="text-sm text-slate-400 mb-1">Sending test to:</p>
              <p className="text-white font-medium">{selectedWebhook.name}</p>
              <p className="text-xs text-slate-500 font-mono mt-1 truncate">{selectedWebhook.url}</p>
            </div>
            
            <div>
              <label className="block text-sm font-medium text-slate-300 mb-2">Event Type</label>
              <Select>
                {EVENT_TYPES.map((event) => (
                  <option key={event.id} value={event.id}>{event.name}</option>
                ))}
              </Select>
            </div>

            <div className="p-4 bg-slate-950 rounded-lg">
              <p className="text-xs text-slate-500 mb-2">Sample Payload</p>
              <pre className="text-xs text-slate-300 font-mono overflow-x-auto">
{`{
  "event": "update_completed",
  "timestamp": "${new Date().toISOString()}",
  "container": {
    "name": "nginx-proxy",
    "host": "local"
  },
  "update": {
    "from": "nginx:1.25.3",
    "to": "nginx:1.25.4"
  }
}`}
              </pre>
            </div>

            <div className="flex justify-end gap-3 pt-4">
              <Button variant="ghost" onClick={() => setShowTestModal(false)}>Cancel</Button>
              <Button icon={<Send className="w-4 h-4" />}>Send Test</Button>
            </div>
          </div>
        )}
      </Modal>
    </div>
  );
}
