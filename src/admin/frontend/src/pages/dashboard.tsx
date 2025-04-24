import { useState, useEffect } from 'react';
import { Link } from '@tanstack/react-router';

interface ModelStats {
  name: string;
  url: string;
  count: number;
}

interface SystemInfo {
  version: string;
  database: string;
  uptime: string;
  memory_usage: string;
}

export function Dashboard() {
  const [modelStats, setModelStats] = useState<ModelStats[]>([]);
  const [systemInfo, setSystemInfo] = useState<SystemInfo | null>(null);
  const [isLoading, setIsLoading] = useState(true);

  useEffect(() => {
    const fetchDashboardData = async () => {
      try {
        const response = await fetch('/api/admin/dashboard/', {
          headers: {
            'Authorization': `Bearer ${localStorage.getItem('djan-go-admin-token')}`
          }
        });
        
        if (response.ok) {
          const data = await response.json();
          setModelStats(data.model_stats);
          setSystemInfo(data.system_info);
        }
      } catch (error) {
        console.error('Failed to fetch dashboard data:', error);
      } finally {
        setIsLoading(false);
      }
    };

    fetchDashboardData();
  }, []);

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <h1 className="text-3xl font-bold tracking-tight">Dashboard</h1>
      </div>
      
      {isLoading ? (
        <div className="flex items-center justify-center h-64">
          <div className="animate-spin rounded-full h-12 w-12 border-t-2 border-b-2 border-primary"></div>
        </div>
      ) : (
        <>
          {/* System Info Card */}
          {systemInfo && (
            <div className="rounded-lg border bg-card text-card-foreground shadow-sm">
              <div className="p-6">
                <h3 className="text-lg font-semibold">System Information</h3>
                <div className="mt-4 grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
                  <div className="rounded-md bg-muted p-4">
                    <div className="text-sm font-medium text-muted-foreground">Version</div>
                    <div className="mt-1 text-2xl font-semibold">{systemInfo.version}</div>
                  </div>
                  <div className="rounded-md bg-muted p-4">
                    <div className="text-sm font-medium text-muted-foreground">Database</div>
                    <div className="mt-1 text-2xl font-semibold">{systemInfo.database}</div>
                  </div>
                  <div className="rounded-md bg-muted p-4">
                    <div className="text-sm font-medium text-muted-foreground">Uptime</div>
                    <div className="mt-1 text-2xl font-semibold">{systemInfo.uptime}</div>
                  </div>
                  <div className="rounded-md bg-muted p-4">
                    <div className="text-sm font-medium text-muted-foreground">Memory Usage</div>
                    <div className="mt-1 text-2xl font-semibold">{systemInfo.memory_usage}</div>
                  </div>
                </div>
              </div>
            </div>
          )}
          
          {/* Model Stats Card */}
          <div className="rounded-lg border bg-card text-card-foreground shadow-sm">
            <div className="p-6">
              <h3 className="text-lg font-semibold">Model Statistics</h3>
              <div className="mt-4">
                {modelStats.length > 0 ? (
                  <div className="overflow-x-auto">
                    <table className="w-full text-sm">
                      <thead>
                        <tr className="border-b">
                          <th className="px-4 py-3 text-left font-medium">Model</th>
                          <th className="px-4 py-3 text-left font-medium">Count</th>
                          <th className="px-4 py-3 text-right font-medium">Actions</th>
                        </tr>
                      </thead>
                      <tbody>
                        {modelStats.map((model) => (
                          <tr key={model.url} className="border-b">
                            <td className="px-4 py-3">{model.name}</td>
                            <td className="px-4 py-3">{model.count}</td>
                            <td className="px-4 py-3 text-right">
                              <Link
                                to={`/models/${model.url}`}
                                className="inline-flex items-center justify-center rounded-md text-sm font-medium ring-offset-background transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:pointer-events-none disabled:opacity-50 bg-primary text-primary-foreground hover:bg-primary/90 h-9 px-4 py-2"
                              >
                                View
                              </Link>
                            </td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  </div>
                ) : (
                  <div className="flex flex-col items-center justify-center py-8">
                    <p className="text-muted-foreground">No models found</p>
                  </div>
                )}
              </div>
            </div>
          </div>
          
          {/* Quick Actions Card */}
          <div className="rounded-lg border bg-card text-card-foreground shadow-sm">
            <div className="p-6">
              <h3 className="text-lg font-semibold">Quick Actions</h3>
              <div className="mt-4 grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
                <Link
                  to="/models"
                  className="group relative flex items-center justify-center rounded-md border p-4 hover:bg-muted"
                >
                  <div className="animate-spotlight"></div>
                  <div className="text-center">
                    <h4 className="text-base font-semibold">Browse Models</h4>
                    <p className="mt-1 text-sm text-muted-foreground">View and manage all models</p>
                  </div>
                </Link>
                <Link
                  to="/settings"
                  className="group relative flex items-center justify-center rounded-md border p-4 hover:bg-muted"
                >
                  <div className="animate-spotlight"></div>
                  <div className="text-center">
                    <h4 className="text-base font-semibold">Settings</h4>
                    <p className="mt-1 text-sm text-muted-foreground">Configure application settings</p>
                  </div>
                </Link>
                <div
                  className="group relative flex items-center justify-center rounded-md border p-4 hover:bg-muted cursor-pointer"
                  onClick={() => window.location.reload()}
                >
                  <div className="animate-spotlight"></div>
                  <div className="text-center">
                    <h4 className="text-base font-semibold">Refresh Data</h4>
                    <p className="mt-1 text-sm text-muted-foreground">Update dashboard information</p>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </>
      )}
    </div>
  );
}
