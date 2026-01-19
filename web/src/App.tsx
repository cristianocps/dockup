import { BrowserRouter, Routes, Route } from 'react-router-dom';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { Layout } from './components/Layout';
import { Dashboard } from './pages/Dashboard';
import { Containers } from './pages/Containers';
import { ContainerDetail } from './pages/ContainerDetail';
import { Stacks } from './pages/Stacks';
import { StackEditor } from './pages/StackEditor';
import { Images } from './pages/Images';
import { Updates } from './pages/Updates';
import { Schedules } from './pages/Schedules';
import { Webhooks } from './pages/Webhooks';
import { Registries } from './pages/Registries';
import { Logs } from './pages/Logs';
import { Settings } from './pages/Settings';

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      refetchOnWindowFocus: false,
      retry: 1,
      staleTime: 10000,
    },
  },
});

function App() {
  return (
    <QueryClientProvider client={queryClient}>
      <BrowserRouter>
        <Routes>
          <Route path="/" element={<Layout />}>
            <Route index element={<Dashboard />} />
            <Route path="containers" element={<Containers />} />
            <Route path="containers/:id" element={<ContainerDetail />} />
            <Route path="stacks" element={<Stacks />} />
            <Route path="stacks/new" element={<StackEditor />} />
            <Route path="stacks/:id" element={<StackEditor />} />
            <Route path="images" element={<Images />} />
            <Route path="updates" element={<Updates />} />
            <Route path="schedules" element={<Schedules />} />
            <Route path="webhooks" element={<Webhooks />} />
            <Route path="registries" element={<Registries />} />
            <Route path="logs" element={<Logs />} />
            <Route path="settings" element={<Settings />} />
          </Route>
        </Routes>
      </BrowserRouter>
    </QueryClientProvider>
  );
}

export default App;
