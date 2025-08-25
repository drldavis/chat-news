import { initializeApp, type FirebaseApp } from 'firebase/app';
import { 
  getAuth, 
  signInWithPopup, 
  signInWithEmailAndPassword,
  createUserWithEmailAndPassword,
  signOut,
  GoogleAuthProvider,
  GithubAuthProvider,
  onAuthStateChanged,
  User,
  type Auth
} from 'firebase/auth';

const firebaseConfig = {
  apiKey: process.env.NEXT_PUBLIC_FIREBASE_API_KEY,
  authDomain: process.env.NEXT_PUBLIC_FIREBASE_AUTH_DOMAIN,
  projectId: process.env.NEXT_PUBLIC_FIREBASE_PROJECT_ID,
  storageBucket: `${process.env.NEXT_PUBLIC_FIREBASE_PROJECT_ID}.appspot.com`,
  messagingSenderId: process.env.NEXT_PUBLIC_FIREBASE_MESSAGING_SENDER_ID,
  appId: process.env.NEXT_PUBLIC_FIREBASE_APP_ID
};

// Only initialize Firebase on the client side and when config is available
let app: FirebaseApp | null = null;
let auth: Auth | null = null;

if (typeof window !== 'undefined' && firebaseConfig.apiKey) {
  app = initializeApp(firebaseConfig);
  auth = getAuth(app);
}

export { auth };

// Providers (only initialize on client side)
let googleProvider: GoogleAuthProvider | null = null;
let githubProvider: GithubAuthProvider | null = null;

if (typeof window !== 'undefined') {
  googleProvider = new GoogleAuthProvider();
  githubProvider = new GithubAuthProvider();
}

// Auth functions with null checks
export const signInWithGoogle = () => {
  if (!auth || !googleProvider) throw new Error('Firebase not initialized');
  return signInWithPopup(auth, googleProvider);
};

export const signInWithGithub = () => {
  if (!auth || !githubProvider) throw new Error('Firebase not initialized');
  return signInWithPopup(auth, githubProvider);
};

export const signInWithEmail = (email: string, password: string) => {
  if (!auth) throw new Error('Firebase not initialized');
  return signInWithEmailAndPassword(auth, email, password);
};

export const signUpWithEmail = (email: string, password: string) => {
  if (!auth) throw new Error('Firebase not initialized');
  return createUserWithEmailAndPassword(auth, email, password);
};

export const signOutUser = () => {
  if (!auth) throw new Error('Firebase not initialized');
  return signOut(auth);
};

export { onAuthStateChanged, type User };