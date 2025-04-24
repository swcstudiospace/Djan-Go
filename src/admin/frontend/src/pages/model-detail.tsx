import { useState, useEffect } from 'react';
import { useParams, useNavigate } from '@tanstack/react-router';
import { ArrowLeft, Save, Trash, AlertCircle } from 'lucide-react';

interface Field {
  name: string;
  label: string;
  type: string;
  value: any;
  required: boolean;
  help_text?: string;
  options?: { value: string; label: string }[];
  error?: string;
}

export function ModelDetail() {
  const { modelName, id } = useParams({ from: '/models/$modelName/$id' });
  const navigate = useNavigate();
  const [fields, setFields] = useState<Field[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [isSaving, setIsSaving] = useState(false);
  const [error, setError] = useState('');
  const [modelDisplayName, setModelDisplayName] = useState('');
  const isNew = id === 'new';

  useEffect(() => {
    if (!modelName) return;
    
    const fetchModelDetail = async () => {
      setIsLoading(true);
      try {
        let url = `/api/admin/models/${modelName}/`;
        if (id !== 'new') {
          url += `${id}/`;
        }
        
        const response = await fetch(url, {
          headers: {
            'Authorization': `Bearer ${localStorage.getItem('djan-go-admin-token')}`
          }
        });
        
        if (response.ok) {
          const data = await response.json();
          setFields(data.fields);
          setModelDisplayName(data.model_display_name);
        }
      } catch (error) {
        console.error('Failed to fetch model detail:', error);
        setError('Failed to load model data');
      } finally {
        setIsLoading(false);
      }
    };

    fetchModelDetail();
  }, [modelName, id]);

  const handleInputChange = (name: string, value: any) => {
    setFields(fields.map(field => 
      field.name === name ? { ...field, value, error: undefined } : field
    ));
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    setIsSaving(true);
    
    const formData = new FormData();
    fields.forEach(field => {
      if (field.value !== undefined && field.value !== null) {
        if (field.type === 'file' && field.value instanceof File) {
          formData.append(field.name, field.value);
        } else {
          formData.append(field.name, String(field.value));
        }
      }
    });
    
    try {
      let url = `/api/admin/models/${modelName}/`;
      let method = 'POST';
      
      if (id !== 'new') {
        url += `${id}/`;
        method = 'PUT';
      }
      
      const response = await fetch(url, {
        method,
        headers: {
          'Authorization': `Bearer ${localStorage.getItem('djan-go-admin-token')}`
        },
        body: formData
      });
      
      const data = await response.json();
      
      if (response.ok) {
        navigate({ to: `/models/${modelName}` });
      } else {
        if (data.errors) {
          setFields(fields.map(field => ({
            ...field,
            error: data.errors[field.name] || undefined
          })));
        } else {
          setError(data.error || 'Failed to save model');
        }
      }
    } catch (error) {
      console.error('Failed to save model:', error);
      setError('An error occurred while saving');
    } finally {
      setIsSaving(false);
    }
  };

  const handleDelete = async () => {
    if (!confirm('Are you sure you want to delete this item?')) {
      return;
    }
    
    try {
      const response = await fetch(`/api/admin/models/${modelName}/${id}/`, {
        method: 'DELETE',
        headers: {
          'Authorization': `Bearer ${localStorage.getItem('djan-go-admin-token')}`
        }
      });
      
      if (response.ok) {
        navigate({ to: `/models/${modelName}` });
      } else {
        const data = await response.json();
        setError(data.error || 'Failed to delete model');
      }
    } catch (error) {
      console.error('Failed to delete model:', error);
      setError('An error occurred while deleting');
    }
  };

  const renderField = (field: Field) => {
    switch (field.type) {
      case 'text':
        return (
          <input
            type="text"
            id={field.name}
            name={field.name}
            value={field.value || ''}
            onChange={(e) => handleInputChange(field.name, e.target.value)}
            required={field.required}
            className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background file:border-0 file:bg-transparent file:text-sm file:font-medium placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50"
          />
        );
      case 'textarea':
        return (
          <textarea
            id={field.name}
            name={field.name}
            value={field.value || ''}
            onChange={(e) => handleInputChange(field.name, e.target.value)}
            required={field.required}
            rows={5}
            className="flex w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50"
          />
        );
      case 'checkbox':
        return (
          <input
            type="checkbox"
            id={field.name}
            name={field.name}
            checked={field.value || false}
            onChange={(e) => handleInputChange(field.name, e.target.checked)}
            className="h-4 w-4 rounded border-input bg-background text-primary focus:ring-primary"
          />
        );
      case 'select':
        return (
          <select
            id={field.name}
            name={field.name}
            value={field.value || ''}
            onChange={(e) => handleInputChange(field.name, e.target.value)}
            required={field.required}
            className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background file:border-0 file:bg-transparent file:text-sm file:font-medium placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50"
          >
            <option value="">Select an option</option>
            {field.options?.map((option) => (
              <option key={option.value} value={option.value}>
                {option.label}
              </option>
            ))}
          </select>
        );
      case 'date':
        return (
          <input
            type="date"
            id={field.name}
            name={field.name}
            value={field.value || ''}
            onChange={(e) => handleInputChange(field.name, e.target.value)}
            required={field.required}
            className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background file:border-0 file:bg-transparent file:text-sm file:font-medium placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50"
          />
        );
      case 'datetime':
        return (
          <input
            type="datetime-local"
            id={field.name}
            name={field.name}
            value={field.value || ''}
            onChange={(e) => handleInputChange(field.name, e.target.value)}
            required={field.required}
            className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background file:border-0 file:bg-transparent file:text-sm file:font-medium placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50"
          />
        );
      case 'number':
        return (
          <input
            type="number"
            id={field.name}
            name={field.name}
            value={field.value || ''}
            onChange={(e) => handleInputChange(field.name, e.target.value)}
            required={field.required}
            className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background file:border-0 file:bg-transparent file:text-sm file:font-medium placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50"
          />
        );
      case 'email':
        return (
          <input
            type="email"
            id={field.name}
            name={field.name}
            value={field.value || ''}
            onChange={(e) => handleInputChange(field.name, e.target.value)}
            required={field.required}
            className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background file:border-0 file:bg-transparent file:text-sm file:font-medium placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50"
          />
        );
      case 'password':
        return (
          <input
            type="password"
            id={field.name}
            name={field.name}
            value={field.value || ''}
            onChange={(e) => handleInputChange(field.name, e.target.value)}
            required={field.required}
            className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background file:border-0 file:bg-transparent file:text-sm file:font-medium placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50"
          />
        );
      case 'file':
        return (
          <div>
            <input
              type="file"
              id={field.name}
              name={field.name}
              onChange={(e) => handleInputChange(field.name, e.target.files?.[0])}
              required={field.required && !field.value}
              className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background file:border-0 file:bg-transparent file:text-sm file:font-medium placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50"
            />
            {typeof field.value === 'string' && field.value && (
              <div className="mt-2">
                <a
                  href={field.value}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="text-sm text-primary hover:underline"
                >
                  Current file
                </a>
              </div>
            )}
          </div>
        );
      default:
        return (
          <input
            type="text"
            id={field.name}
            name={field.name}
            value={field.value || ''}
            onChange={(e) => handleInputChange(field.name, e.target.value)}
            required={field.required}
            className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background file:border-0 file:bg-transparent file:text-sm file:font-medium placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50"
          />
        );
    }
  };

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div className="flex items-center space-x-2">
          <button
            onClick={() => navigate({ to: `/models/${modelName}` })}
            className="inline-flex items-center justify-center rounded-md text-sm font-medium ring-offset-background transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:pointer-events-none disabled:opacity-50 border border-input bg-background hover:bg-accent hover:text-accent-foreground h-10 px-4 py-2"
          >
            <ArrowLeft className="mr-2 h-4 w-4" />
            Back
          </button>
          <h1 className="text-3xl font-bold tracking-tight">
            {isNew ? `New ${modelDisplayName}` : `Edit ${modelDisplayName}`}
          </h1>
        </div>
        
        {!isNew && (
          <button
            onClick={handleDelete}
            className="inline-flex items-center justify-center rounded-md text-sm font-medium ring-offset-background transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:pointer-events-none disabled:opacity-50 bg-destructive text-destructive-foreground hover:bg-destructive/90 h-10 px-4 py-2"
          >
            <Trash className="mr-2 h-4 w-4" />
            Delete
          </button>
        )}
      </div>
      
      {isLoading ? (
        <div className="flex items-center justify-center h-64">
          <div className="animate-spin rounded-full h-12 w-12 border-t-2 border-b-2 border-primary"></div>
        </div>
      ) : (
        <div className="rounded-lg border bg-card text-card-foreground shadow-sm">
          <div className="p-6">
            {error && (
              <div className="mb-6 flex items-center gap-2 rounded-md bg-destructive/15 p-3 text-sm text-destructive">
                <AlertCircle className="h-4 w-4" />
                <span>{error}</span>
              </div>
            )}
            
            <form onSubmit={handleSubmit}>
              <div className="grid gap-6">
                {fields.map((field) => (
                  <div key={field.name} className="grid gap-2">
                    <label
                      htmlFor={field.name}
                      className="text-sm font-medium leading-none peer-disabled:cursor-not-allowed peer-disabled:opacity-70"
                    >
                      {field.label}
                      {field.required && <span className="text-destructive ml-1">*</span>}
                    </label>
                    {renderField(field)}
                    {field.help_text && (
                      <p className="text-sm text-muted-foreground">{field.help_text}</p>
                    )}
                    {field.error && (
                      <p className="text-sm text-destructive">{field.error}</p>
                    )}
                  </div>
                ))}
                
                <div className="flex items-center justify-end space-x-2 pt-4">
                  <button
                    type="button"
                    onClick={() => navigate({ to: `/models/${modelName}` })}
                    className="inline-flex items-center justify-center rounded-md text-sm font-medium ring-offset-background transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:pointer-events-none disabled:opacity-50 border border-input bg-background hover:bg-accent hover:text-accent-foreground h-10 px-4 py-2"
                  >
                    Cancel
                  </button>
                  <button
                    type="submit"
                    disabled={isSaving}
                    className="inline-flex items-center justify-center rounded-md text-sm font-medium ring-offset-background transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:pointer-events-none disabled:opacity-50 bg-primary text-primary-foreground hover:bg-primary/90 h-10 px-4 py-2"
                  >
                    {isSaving ? (
                      <>
                        <div className="mr-2 h-4 w-4 animate-spin rounded-full border-2 border-background border-t-transparent"></div>
                        Saving...
                      </>
                    ) : (
                      <>
                        <Save className="mr-2 h-4 w-4" />
                        Save
                      </>
                    )}
                  </button>
                </div>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  );
}
