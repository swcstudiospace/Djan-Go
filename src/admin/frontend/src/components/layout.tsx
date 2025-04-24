import { useState, useEffect } from 'react';
import { Link, useRouter } from '@tanstack/react-router';
import { useTheme } from './theme-provider';
import { Sun, Moon, Menu, X, LogOut, Home, Database, Settings } from 'lucide-react';

export function Layout({ children }: { children: React.ReactNode }) {
  const { theme, setTheme } = useTheme();
  const [isMobileMenuOpen, setIsMobileMenuOpen] = useState(false);
  const [models, setModels] = useState<{ name: string; url: string }[]>([]);
  const [isAuthenticated, setIsAuthenticated] = useState(false);
  const router = useRouter();

  useEffect(() => {
    const token = localStorage.getItem('djan-go-admin-token');
    if (token) {
      setIsAuthenticated(true);
      fetchModels();
    } else {
      setIsAuthenticated(false);
      if (router.state.location.pathname !== '/login') {
        router.navigate({ to: '/login' });
      }
    }
  }, [router]);

  const fetchModels = async () => {
    try {
      const response = await fetch('/api/admin/models/', {
        headers: {
          'Authorization': `Bearer ${localStorage.getItem('djan-go-admin-token')}`
        }
      });
      
      if (response.ok) {
        const data = await response.json();
        setModels(data.models);
      }
    } catch (error) {
      console.error('Failed to fetch models:', error);
    }
  };

  const handleLogout = () => {
    localStorage.removeItem('djan-go-admin-token');
    setIsAuthenticated(false);
    router.navigate({ to: '/login' });
  };

  const toggleTheme = () => {
    setTheme(theme === 'dark' ? 'light' : 'dark');
  };

  if (!isAuthenticated && router.state.location.pathname !== '/login') {
    return null;
  }

  if (router.state.location.pathname === '/login') {
    return <>{children}</>;
  }

  return (
    <div className="min-h-screen bg-background">
      {/* Header */}
      <header className="sticky top-0 z-40 border-b bg-background">
        <div className="container flex h-16 items-center justify-between px-4">
          <div className="flex items-center">
            <Link to="/" className="flex items-center space-x-2">
              <span className="text-xl font-bold text-primary">Djan-GO Admin</span>
            </Link>
          </div>
          
          <div className="flex items-center space-x-4">
            <button
              onClick={toggleTheme}
              className="rounded-full p-2 hover:bg-muted"
              aria-label="Toggle theme"
            >
              {theme === 'dark' ? <Sun className="h-5 w-5" /> : <Moon className="h-5 w-5" />}
            </button>
            
            <button
              onClick={handleLogout}
              className="flex items-center space-x-1 rounded-md px-3 py-2 text-sm font-medium hover:bg-muted"
            >
              <LogOut className="h-4 w-4" />
              <span>Logout</span>
            </button>
            
            <button
              onClick={() => setIsMobileMenuOpen(!isMobileMenuOpen)}
              className="block md:hidden rounded-md p-2 hover:bg-muted"
            >
              {isMobileMenuOpen ? <X className="h-5 w-5" /> : <Menu className="h-5 w-5" />}
            </button>
          </div>
        </div>
      </header>
      
      <div className="container flex-1 items-start md:grid md:grid-cols-[220px_minmax(0,1fr)] md:gap-6 lg:grid-cols-[240px_minmax(0,1fr)] lg:gap-10">
        {/* Sidebar */}
        <aside className={`
          fixed top-16 z-30 -ml-2 h-[calc(100vh-4rem)] w-full shrink-0 overflow-y-auto border-r bg-background md:sticky md:block
          ${isMobileMenuOpen ? 'block' : 'hidden md:block'}
        `}>
          <div className="py-6 pr-6 lg:py-8">
            <nav className="flex flex-col space-y-2 px-4">
              <Link
                to="/"
                className="flex items-center space-x-2 rounded-md px-3 py-2 text-sm font-medium hover:bg-muted"
                activeProps={{ className: 'bg-muted' }}
              >
                <Home className="h-4 w-4" />
                <span>Dashboard</span>
              </Link>
              
              <div className="py-2">
                <h3 className="mb-2 px-3 text-sm font-semibold">Models</h3>
                <div className="space-y-1">
                  {models.map((model) => (
                    <Link
                      key={model.url}
                      to={`/models/${model.url}`}
                      className="flex items-center space-x-2 rounded-md px-3 py-2 text-sm font-medium hover:bg-muted"
                      activeProps={{ className: 'bg-muted' }}
                    >
                      <Database className="h-4 w-4" />
                      <span>{model.name}</span>
                    </Link>
                  ))}
                </div>
              </div>
              
              <Link
                to="/settings"
                className="flex items-center space-x-2 rounded-md px-3 py-2 text-sm font-medium hover:bg-muted"
                activeProps={{ className: 'bg-muted' }}
              >
                <Settings className="h-4 w-4" />
                <span>Settings</span>
              </Link>
            </nav>
          </div>
        </aside>
        
        {/* Main content */}
        <main className="flex-1 py-6 px-4 md:px-6 lg:px-8">
          {children}
        </main>
      </div>
      
      {/* Footer */}
      <footer className="border-t py-6 md:py-0">
        <div className="container flex flex-col items-center justify-between gap-4 md:h-16 md:flex-row">
          <p className="text-sm text-muted-foreground">
            &copy; {new Date().getFullYear()} Djan-GO Admin. All rights reserved.
          </p>
        </div>
      </footer>
    </div>
  );
}
