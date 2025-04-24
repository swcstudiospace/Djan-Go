# Django-Go Admin UI Example

This example demonstrates how to use the Django-Go admin UI with React components. It creates a simple application with User, Product, and Order models and registers them with the admin site.

## Features

- React-based admin UI with TypeScript
- Tailwind CSS for styling
- Sample models for demonstration
- CRUD operations for all models
- Search, filter, and pagination functionality
- Responsive design

## Running the Example

To run this example, follow these steps:

1. Make sure you have Go installed on your system
2. Build the React frontend:

```bash
cd ../../src/admin/frontend
npm install
npm run build
```

3. Run the example:

```bash
cd ../../../examples/admin-ui
go run main.go
```

4. Open your browser and navigate to http://localhost:8000/admin/
5. Login with the following credentials:
   - Username: admin
   - Email: admin@example.com

## Models

This example includes the following models:

### User

- Username (string, required)
- Email (string, required)
- FirstName (string)
- LastName (string)
- IsActive (boolean)
- IsStaff (boolean)

### Product

- Name (string, required)
- Description (string)
- Price (float64, required)
- Stock (int)
- IsAvailable (boolean)

### Order

- UserID (uint, required)
- ProductID (uint, required)
- Quantity (int, required)
- Total (float64)
- Status (string)

## Admin Configuration

Each model is registered with the admin site with specific configurations:

- List display fields
- List filter fields
- Search fields
- Ordering
- Items per page
- Read-only fields

## React Admin UI

The admin UI is built with React and TypeScript, using Tailwind CSS for styling. It provides a modern, responsive interface for managing your data.

Key features of the React admin UI:

- Dashboard with model statistics
- List views with sorting, filtering, and pagination
- Detail views for creating, editing, and deleting records
- Form validation
- Responsive design for mobile and desktop
