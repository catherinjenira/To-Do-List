# Full-Stack To-Do List

This project contains a React frontend that uses Firebase for authentication and data storage. The Go backend is optional and not required for the main functionality.

## Architecture Options

### Option 1: Frontend-Only (Recommended)
- React frontend with Firebase SDK
- Direct integration with Firebase Auth and Firestore
- No backend server required

### Option 2: Backend + Frontend
- Go backend with Firebase Admin SDK
- React frontend making API calls to Go server
- Backend handles Firebase operations

## Prerequisites

- Node.js + npm
- Firebase project with Firestore and Authentication enabled

## Firebase Setup

1. Create a Firebase project at https://console.firebase.google.com/
2. Enable Firestore Database
3. Enable Authentication with Email/Password provider
4. **For Backend**: Enable Cloud Firestore API at https://console.developers.google.com/apis/api/firestore.googleapis.com/overview?project=YOUR_PROJECT_ID
5. Copy your Firebase config to `frontend/src/firebase.js`

## Frontend Setup (Frontend-Only)

```bash
cd frontend
npm install
npm start
```

Frontend runs on `http://localhost:3000`.

## Backend Setup (Optional)

If you want to use the Go backend instead of the frontend-only approach:

### Prerequisites for Backend
- Firebase service account key (different from client config)
- Go 1.21+

### Firebase Service Account Setup
1. Go to Firebase Console → Project Settings → Service Accounts
2. Click "Generate new private key"
3. Download the JSON file and place it as `backend/firebase-service-account.json`
4. Or set the `FIREBASE_SERVICE_ACCOUNT_KEY` environment variable with the JSON content

### Running the Backend
```bash
cd backend
go mod tidy
go run main.go
```

Backend runs on `http://localhost:8080`.

**Note**: The backend will run in demo mode if Firebase credentials are not configured, providing helpful setup instructions instead of failing.

## Features

- User authentication (register/login/logout)
- Create, read, update, and delete tasks
- Real-time data synchronization with Firestore
- Responsive UI

## Current Implementation

The project is currently configured for **Frontend-Only** mode using Firebase directly from the React application. This approach is recommended as it:

- ✅ Requires no backend server
- ✅ Uses Firebase's built-in security and scaling
- ✅ Provides real-time updates
- ✅ Simpler deployment

The Go backend exists as an alternative implementation. It can run in demo mode (without Firebase setup) to show setup instructions, or with proper Firebase service account credentials for full functionality.

## Deployment

### Frontend-Only Deployment (Recommended)

Since the app uses Firebase directly from the frontend, deployment is straightforward. The project includes a `firebase.json` configuration file for Firebase Hosting.

#### Option 1: Firebase Hosting (Recommended)
```bash
cd frontend
npm run build
cd ..
firebase login
firebase init hosting  # Select the frontend/build directory when prompted
firebase deploy
```

#### Option 2: Vercel
```bash
cd frontend
npm install -g vercel
vercel --prod
```

#### Option 3: Netlify
```bash
cd frontend
npm install -g netlify-cli
netlify deploy --prod --dir=build
```

### Backend + Frontend Deployment (Optional)

If you want to deploy the full stack with the Go backend:

#### Backend Deployment
Choose one of these platforms for the Go backend:

**Railway:**
```bash
cd backend
railway login
railway init
railway up
```

**Heroku:**
```bash
cd backend
heroku create your-app-name
git push heroku main
```

**DigitalOcean App Platform:**
- Connect your GitHub repo
- Set build command: `go build -o main .`
- Set run command: `./main`

#### Frontend Deployment (with Backend)
Deploy the frontend to any static hosting service, then update the API base URL in `frontend/src/services/api.js` to point to your deployed backend.

### Environment Variables

For production deployment, set these environment variables:

**Frontend:**
- `REACT_APP_FIREBASE_API_KEY`
- `REACT_APP_FIREBASE_AUTH_DOMAIN`
- `REACT_APP_FIREBASE_PROJECT_ID`
- `REACT_APP_FIREBASE_STORAGE_BUCKET`
- `REACT_APP_FIREBASE_MESSAGING_SENDER_ID`
- `REACT_APP_FIREBASE_APP_ID`

**Backend (if used):**
- `FIREBASE_SERVICE_ACCOUNT_KEY` (JSON string of service account key)
- `PORT` (default: 8080)

## Security Notes

- Never commit Firebase service account keys to version control
- The `.gitignore` file is configured to exclude sensitive files
- Use environment variables for production deployments
- Enable Firebase Security Rules for production
