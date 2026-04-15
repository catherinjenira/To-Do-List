// Import the functions you need from the SDKs you need
import { initializeApp } from "firebase/app";
import { getAnalytics } from "firebase/analytics";
import { getAuth } from "firebase/auth";
import { getFirestore } from "firebase/firestore";

// Your web app's Firebase configuration
// For Firebase JS SDK v7.20.0 and later, measurementId is optional
const firebaseConfig = {
  apiKey: "AIzaSyAAc-zyZxTa64YQjH6mNU6BKuZT74SMwNg",
  authDomain: "dbms-projects-e5f7d.firebaseapp.com",
  projectId: "dbms-projects-e5f7d",
  storageBucket: "dbms-projects-e5f7d.firebasestorage.app",
  messagingSenderId: "467167991972",
  appId: "1:467167991972:web:47e2fd7b566a42af382e31",
  measurementId: "G-68EKJ2M649"
};

// Initialize Firebase
const app = initializeApp(firebaseConfig);

// Initialize Firebase services
export const auth = getAuth(app);
export const db = getFirestore(app);

// Initialize Analytics (only in production)
let analytics;
if (process.env.NODE_ENV === 'production') {
  analytics = getAnalytics(app);
}

export { analytics };
export default app;