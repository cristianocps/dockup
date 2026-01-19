import { useState } from 'react';
import { NavLink, Outlet, useLocation } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import clsx from 'clsx';
import {
  LayoutDashboard,
  Container,
  Layers,
  Image,
  RefreshCw,
  Clock,
  Bell,
  Database,
  FileText,
  Settings,
  Menu,
  X,
  ChevronRight,
  Wifi,
  WifiOff,
} from 'lucide-react';
import { api } from '../services/api';
import { StatusIndicator } from './ui/StatusIndicator';

const navigation = [
  { name: 'Dashboard', href: '/', icon: LayoutDashboard },
  { name: 'Containers', href: '/containers', icon: Container },
  { name: 'Stacks', href: '/stacks', icon: Layers },
  { name: 'Images', href: '/images', icon: Image },
  { name: 'Updates', href: '/updates', icon: RefreshCw },
  { name: 'Schedules', href: '/schedules', icon: Clock },
  { name: 'Webhooks', href: '/webhooks', icon: Bell },
  { name: 'Registries', href: '/registries', icon: Database },
  { name: 'Logs', href: '/logs', icon: FileText },
  { name: 'Settings', href: '/settings', icon: Settings },
];

export function Layout() {
  const [sidebarOpen, setSidebarOpen] = useState(false);
  const location = useLocation();

  const { data: stats } = useQuery({
    queryKey: ['stats'],
    queryFn: api.getStats,
    refetchInterval: 30000,
  });

  const { data: health } = useQuery({
    queryKey: ['health'],
    queryFn: async () => {
      const res = await fetch('/health');
      return res.json();
    },
    refetchInterval: 10000,
  });

  const isConnected = health?.status === 'healthy';

  return (
    <div className="min-h-screen bg-slate-950 flex">
      {/* Mobile sidebar backdrop */}
      {sidebarOpen && (
        <div
          className="fixed inset-0 z-40 bg-black/60 lg:hidden"
          onClick={() => setSidebarOpen(false)}
        />
      )}

      {/* Sidebar */}
      <aside
        className={clsx(
          'fixed inset-y-0 left-0 z-50 w-64 bg-slate-900 border-r border-slate-800 flex flex-col transition-transform duration-300 lg:translate-x-0 lg:static',
          sidebarOpen ? 'translate-x-0' : '-translate-x-full'
        )}
      >
        {/* Logo */}
        <div className="flex items-center justify-between h-16 px-4 border-b border-slate-800">
          <NavLink to="/" className="flex items-center gap-3">
            <div className="w-9 h-9 bg-gradient-to-br from-cyan-400 to-blue-500 rounded-lg flex items-center justify-center logo-pulse">
              <Container className="w-5 h-5 text-white" />
            </div>
            <div>
              <h1 className="text-lg font-bold text-white">Dockup</h1>
              <p className="text-[10px] text-slate-500 -mt-0.5">Auto-Update System</p>
            </div>
          </NavLink>
          <button
            className="p-1 text-slate-400 hover:text-white lg:hidden"
            onClick={() => setSidebarOpen(false)}
          >
            <X className="w-5 h-5" />
          </button>
        </div>

        {/* Connection Status */}
        <div className="px-4 py-3 border-b border-slate-800">
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-2">
              {isConnected ? (
                <Wifi className="w-4 h-4 text-emerald-400" />
              ) : (
                <WifiOff className="w-4 h-4 text-red-400" />
              )}
              <span className="text-sm text-slate-400">
                {isConnected ? 'Connected' : 'Disconnected'}
              </span>
            </div>
            <StatusIndicator status={isConnected ? 'online' : 'offline'} size="sm" />
          </div>
        </div>

        {/* Navigation */}
        <nav className="flex-1 overflow-y-auto py-4 px-3">
          <ul className="space-y-1">
            {navigation.map((item) => {
              const isActive = location.pathname === item.href || 
                (item.href !== '/' && location.pathname.startsWith(item.href));
              
              return (
                <li key={item.name}>
                  <NavLink
                    to={item.href}
                    onClick={() => setSidebarOpen(false)}
                    className={clsx(
                      'flex items-center gap-3 px-3 py-2.5 rounded-lg text-sm font-medium transition-all duration-200',
                      isActive
                        ? 'bg-slate-800 text-white'
                        : 'text-slate-400 hover:text-white hover:bg-slate-800/50'
                    )}
                  >
                    <item.icon className={clsx('w-5 h-5', isActive && 'text-cyan-400')} />
                    <span className="flex-1">{item.name}</span>
                    {item.name === 'Updates' && (stats?.updates_available ?? 0) > 0 && (
                      <span className="px-2 py-0.5 text-xs font-bold bg-amber-500/20 text-amber-400 rounded-full">
                        {stats?.updates_available}
                      </span>
                    )}
                    {isActive && <ChevronRight className="w-4 h-4 text-slate-500" />}
                  </NavLink>
                </li>
              );
            })}
          </ul>
        </nav>

        {/* Quick Stats */}
        <div className="p-4 border-t border-slate-800">
          <div className="grid grid-cols-2 gap-3">
            <div className="bg-slate-800/50 rounded-lg p-3">
              <div className="text-2xl font-bold text-white">{stats?.total_containers || 0}</div>
              <div className="text-xs text-slate-500">Containers</div>
            </div>
            <div className="bg-slate-800/50 rounded-lg p-3">
              <div className="text-2xl font-bold text-amber-400">{stats?.updates_available || 0}</div>
              <div className="text-xs text-slate-500">Updates</div>
            </div>
          </div>
        </div>

        {/* Version */}
        <div className="px-4 py-3 border-t border-slate-800">
          <div className="text-xs text-slate-600 text-center">
            Dockup v{health?.version || 'dev'}
          </div>
        </div>
      </aside>

      {/* Main content */}
      <div className="flex-1 flex flex-col min-w-0">
        {/* Header */}
        <header className="h-16 bg-slate-900/80 backdrop-blur-sm border-b border-slate-800 flex items-center justify-between px-4 lg:px-6 sticky top-0 z-30">
          <div className="flex items-center gap-4">
            <button
              className="p-2 text-slate-400 hover:text-white lg:hidden"
              onClick={() => setSidebarOpen(true)}
            >
              <Menu className="w-5 h-5" />
            </button>
            
            {/* Breadcrumb */}
            <Breadcrumb />
          </div>

          {/* Header Actions */}
          <div className="flex items-center gap-3">
            <button className="relative p-2 text-slate-400 hover:text-white rounded-lg hover:bg-slate-800 transition-colors">
              <Bell className="w-5 h-5" />
              {(stats?.updates_available ?? 0) > 0 && (
                <span className="absolute top-1 right-1 w-2 h-2 bg-amber-500 rounded-full" />
              )}
            </button>
            <button className="p-2 text-slate-400 hover:text-white rounded-lg hover:bg-slate-800 transition-colors">
              <Settings className="w-5 h-5" />
            </button>
            <div className="w-8 h-8 bg-gradient-to-br from-purple-400 to-pink-500 rounded-full flex items-center justify-center text-white text-sm font-bold">
              D
            </div>
          </div>
        </header>

        {/* Page content */}
        <main className="flex-1 overflow-y-auto">
          <div className="p-4 lg:p-6 max-w-7xl mx-auto">
            <Outlet />
          </div>
        </main>
      </div>
    </div>
  );
}

function Breadcrumb() {
  const location = useLocation();
  const pathSegments = location.pathname.split('/').filter(Boolean);
  
  if (pathSegments.length === 0) {
    return <h1 className="text-lg font-semibold text-white">Dashboard</h1>;
  }

  const getPageTitle = (segment: string) => {
    const titles: Record<string, string> = {
      containers: 'Containers',
      stacks: 'Stacks',
      images: 'Images',
      updates: 'Updates',
      schedules: 'Schedules',
      webhooks: 'Webhooks',
      registries: 'Registries',
      logs: 'Logs',
      settings: 'Settings',
    };
    return titles[segment] || segment;
  };

  return (
    <nav className="flex items-center gap-2 text-sm">
      <NavLink to="/" className="text-slate-400 hover:text-white transition-colors">
        Dashboard
      </NavLink>
      {pathSegments.map((segment, index) => (
        <span key={segment} className="flex items-center gap-2">
          <ChevronRight className="w-4 h-4 text-slate-600" />
          {index === pathSegments.length - 1 ? (
            <span className="text-white font-medium">{getPageTitle(segment)}</span>
          ) : (
            <NavLink
              to={`/${pathSegments.slice(0, index + 1).join('/')}`}
              className="text-slate-400 hover:text-white transition-colors"
            >
              {getPageTitle(segment)}
            </NavLink>
          )}
        </span>
      ))}
    </nav>
  );
}
