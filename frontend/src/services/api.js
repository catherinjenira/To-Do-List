import {
  signInWithEmailAndPassword,
  createUserWithEmailAndPassword,
  signOut,
  onAuthStateChanged
} from "firebase/auth";
import {
  collection,
  addDoc,
  getDocs,
  doc,
  updateDoc,
  deleteDoc,
  query,
  orderBy,
  where,
  getDoc
} from "firebase/firestore";
import { auth, db } from "../firebase";

const AUTH_STORAGE_KEY = "todo-auth";

// Auth state observer
let currentUser = null;
onAuthStateChanged(auth, (user) => {
  currentUser = user;
});

export const getStoredAuth = () => {
  const rawValue = localStorage.getItem(AUTH_STORAGE_KEY);
  if (!rawValue) return null;

  try {
    return JSON.parse(rawValue);
  } catch (error) {
    localStorage.removeItem(AUTH_STORAGE_KEY);
    return null;
  }
};

export const setStoredAuth = (auth) => {
  localStorage.setItem(AUTH_STORAGE_KEY, JSON.stringify(auth));
};

export const clearStoredAuth = () => {
  localStorage.removeItem(AUTH_STORAGE_KEY);
};

export const login = async (credentials) => {
  try {
    const userCredential = await signInWithEmailAndPassword(
      auth,
      credentials.email,
      credentials.password
    );

    const user = userCredential.user;
    const authData = {
      token: await user.getIdToken(),
      user: {
        id: user.uid,
        name: user.displayName || user.email,
        email: user.email,
      },
    };

    setStoredAuth(authData);
    return authData;
  } catch (error) {
    console.error("Error logging in:", error);
    throw error;
  }
};

export const register = async (userData) => {
  try {
    const userCredential = await createUserWithEmailAndPassword(
      auth,
      userData.email,
      userData.password
    );

    const user = userCredential.user;
    const authData = {
      token: await user.getIdToken(),
      user: {
        id: user.uid,
        name: userData.name,
        email: user.email,
      },
    };

    setStoredAuth(authData);
    return authData;
  } catch (error) {
    console.error("Error registering:", error);
    throw error;
  }
};

export const logout = async () => {
  try {
    await signOut(auth);
    clearStoredAuth();
  } catch (error) {
    console.error("Error logging out:", error);
    throw error;
  }
};

export const getCurrentUser = async () => {
  return new Promise((resolve, reject) => {
    const unsubscribe = onAuthStateChanged(auth, async (user) => {
      unsubscribe();
      if (user) {
        resolve({
          id: user.uid,
          name: user.displayName || user.email,
          email: user.email,
        });
      } else {
        reject(new Error("User not authenticated"));
      }
    });
  });
};

export const getTasks = async () => {
  try {
    if (!currentUser) throw new Error("User not authenticated");

    const q = query(
      collection(db, "tasks"),
      where("userId", "==", currentUser.uid),
      orderBy("createdAt", "desc")
    );

    const querySnapshot = await getDocs(q);
    const tasks = [];

    querySnapshot.forEach((doc) => {
      tasks.push({
        id: doc.id,
        ...doc.data(),
        createdAt: doc.data().createdAt?.toDate?.() || new Date(doc.data().createdAt),
        updatedAt: doc.data().updatedAt?.toDate?.() || new Date(doc.data().updatedAt),
      });
    });

    return tasks;
  } catch (error) {
    console.error("Error getting tasks:", error);
    throw error;
  }
};

export const createTask = async (taskData) => {
  try {
    if (!currentUser) throw new Error("User not authenticated");

    const now = new Date();
    const task = {
      title: taskData.title,
      completed: false,
      userId: currentUser.uid,
      createdAt: now,
      updatedAt: now,
    };

    const docRef = await addDoc(collection(db, "tasks"), task);
    return {
      id: docRef.id,
      ...task,
    };
  } catch (error) {
    console.error("Error creating task:", error);
    throw error;
  }
};

export const toggleTask = async (taskId) => {
  try {
    if (!currentUser) throw new Error("User not authenticated");

    const taskRef = doc(db, "tasks", taskId);
    const taskSnap = await getDoc(taskRef);

    if (!taskSnap.exists()) throw new Error("Task not found");

    const taskData = taskSnap.data();

    // Check if task belongs to user
    if (taskData.userId !== currentUser.uid) throw new Error("Task not found");

    const updatedTask = {
      ...taskData,
      completed: !taskData.completed,
      updatedAt: new Date(),
    };

    await updateDoc(taskRef, {
      completed: updatedTask.completed,
      updatedAt: updatedTask.updatedAt,
    });

    return {
      id: taskId,
      ...updatedTask,
      createdAt: updatedTask.createdAt?.toDate?.() || new Date(updatedTask.createdAt),
      updatedAt: updatedTask.updatedAt,
    };
  } catch (error) {
    console.error("Error toggling task:", error);
    throw error;
  }
};

export const deleteTask = async (taskId) => {
  try {
    if (!currentUser) throw new Error("User not authenticated");

    await deleteDoc(doc(db, "tasks", taskId));
  } catch (error) {
    console.error("Error deleting task:", error);
    throw error;
  }
};
