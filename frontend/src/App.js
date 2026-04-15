import React, { useEffect, useState } from "react";
import "./App.css";
import {
  clearStoredAuth,
  createTask,
  deleteTask,
  getCurrentUser,
  getStoredAuth,
  getTasks,
  login,
  logout,
  register,
  setStoredAuth,
  toggleTask,
} from "./services/api";

const defaultLoginForm = {
  email: "demo@todo.app",
  password: "password123",
};

const defaultRegisterForm = {
  name: "",
  email: "",
  password: "",
};

function App() {
  const [auth, setAuth] = useState(() => getStoredAuth());
  const [authMode, setAuthMode] = useState("login");
  const [loginForm, setLoginForm] = useState(defaultLoginForm);
  const [registerForm, setRegisterForm] = useState(defaultRegisterForm);
  const [tasks, setTasks] = useState([]);
  const [newTask, setNewTask] = useState("");
  const [loading, setLoading] = useState(true);
  const [authLoading, setAuthLoading] = useState(Boolean(getStoredAuth()?.token));
  const [submittingAuth, setSubmittingAuth] = useState(false);
  const [error, setError] = useState("");
  const [authError, setAuthError] = useState("");

  useEffect(() => {
    if (!auth?.token) {
      setAuthLoading(false);
      setLoading(false);
      return;
    }

    restoreSession();
  }, [auth?.token]);

  useEffect(() => {
    if (!auth?.token) {
      setTasks([]);
      return;
    }

    fetchTasks();
  }, [auth?.token]);

  const restoreSession = async () => {
    try {
      setAuthLoading(true);
      const user = await getCurrentUser();
      const nextAuth = { ...auth, user };
      setAuth(nextAuth);
      setStoredAuth(nextAuth);
      setAuthError("");
    } catch (err) {
      clearStoredAuth();
      setAuth(null);
      setAuthError("Your session expired. Please log in again.");
    } finally {
      setAuthLoading(false);
    }
  };

  const fetchTasks = async () => {
    try {
      setLoading(true);
      const tasksData = await getTasks();
      setTasks(tasksData);
      setError("");
    } catch (err) {
      setError("Failed to load your tasks. Please check if the backend is running.");
      console.error("Error loading tasks:", err);
    } finally {
      setLoading(false);
    }
  };

  const completeAuth = (response) => {
    const nextAuth = { token: response.token, user: response.user };
    setStoredAuth(nextAuth);
    setAuth(nextAuth);
    setAuthError("");
  };

  const handleLoginSubmit = async (event) => {
    event.preventDefault();

    try {
      setSubmittingAuth(true);
      const response = await login(loginForm);
      completeAuth(response);
    } catch (err) {
      setAuthError("Invalid email or password.");
      console.error("Error logging in:", err);
    } finally {
      setSubmittingAuth(false);
    }
  };

  const handleRegisterSubmit = async (event) => {
    event.preventDefault();

    if (!registerForm.name.trim()) {
      setAuthError("Please enter your name.");
      return;
    }

    if (!registerForm.email.trim()) {
      setAuthError("Please enter your email address.");
      return;
    }

    if (registerForm.password.length < 6) {
      setAuthError("Password must be at least 6 characters long.");
      return;
    }

    try {
      setSubmittingAuth(true);
      const response = await register(registerForm);
      completeAuth(response);
      setRegisterForm(defaultRegisterForm);
    } catch (err) {
      setAuthError(
        err?.response?.data?.error || "Could not create your account. Please try again."
      );
      console.error("Error registering:", err);
    } finally {
      setSubmittingAuth(false);
    }
  };

  const handleLogout = async () => {
    try {
      await logout();
    } catch (err) {
      console.error("Error logging out:", err);
    } finally {
      clearStoredAuth();
      setAuth(null);
      setTasks([]);
      setError("");
    }
  };

  const handleAddTask = async (event) => {
    event.preventDefault();
    if (!newTask.trim()) return;

    try {
      const addedTask = await createTask({ title: newTask.trim() });
      setTasks([addedTask, ...tasks]);
      setNewTask("");
      setError("");
    } catch (err) {
      setError("Failed to add task. Please try again.");
      console.error("Error adding task:", err);
    }
  };

  const handleToggleTask = async (id) => {
    try {
      const updatedTask = await toggleTask(id);
      setTasks(tasks.map((task) => (task.id === id ? updatedTask : task)));
      setError("");
    } catch (err) {
      setError("Failed to update task. Please try again.");
      console.error("Error toggling task:", err);
    }
  };

  const handleDeleteTask = async (id) => {
    try {
      await deleteTask(id);
      setTasks(tasks.filter((task) => task.id !== id));
      setError("");
    } catch (err) {
      setError("Failed to delete task. Please try again.");
      console.error("Error deleting task:", err);
    }
  };

  const stats = {
    total: tasks.length,
    completed: tasks.filter((task) => task.completed).length,
    pending: tasks.filter((task) => !task.completed).length,
  };

  if (!auth?.token) {
    return (
      <div className="App auth-app">
        <div className="auth-shell">
          <div className="auth-card">
            <div className="auth-copy">
              <p className="eyebrow">Secure access</p>
              <h1>{authMode === "login" ? "Log in to your to-do workspace" : "Create your account"}</h1>
              <p>Each account keeps its own saved session and its own task list.</p>
            </div>

            {(authError || error) && (
              <div className="error-message">{authError || error}</div>
            )}

            <div className="auth-tabs">
              <button
                type="button"
                className={`tab-button ${authMode === "login" ? "active" : ""}`}
                onClick={() => {
                  setAuthMode("login");
                  setAuthError("");
                }}
              >
                Log In
              </button>
              <button
                type="button"
                className={`tab-button ${authMode === "register" ? "active" : ""}`}
                onClick={() => {
                  setAuthMode("register");
                  setAuthError("");
                }}
              >
                Sign Up
              </button>
            </div>

            {authMode === "login" ? (
              <form onSubmit={handleLoginSubmit} className="login-form">
                <label className="field">
                  <span>Email</span>
                  <input
                    type="email"
                    value={loginForm.email}
                    onChange={(event) =>
                      setLoginForm({ ...loginForm, email: event.target.value })
                    }
                    placeholder="demo@todo.app"
                  />
                </label>

                <label className="field">
                  <span>Password</span>
                  <input
                    type="password"
                    value={loginForm.password}
                    onChange={(event) =>
                      setLoginForm({ ...loginForm, password: event.target.value })
                    }
                    placeholder="password123"
                  />
                </label>

                <button type="submit" className="primary-button" disabled={submittingAuth}>
                  {submittingAuth ? "Signing in..." : "Log In"}
                </button>
              </form>
            ) : (
              <form onSubmit={handleRegisterSubmit} className="login-form">
                <label className="field">
                  <span>Name</span>
                  <input
                    type="text"
                    value={registerForm.name}
                    onChange={(event) =>
                      setRegisterForm({ ...registerForm, name: event.target.value })
                    }
                    placeholder="Your name"
                  />
                </label>

                <label className="field">
                  <span>Email</span>
                  <input
                    type="email"
                    value={registerForm.email}
                    onChange={(event) =>
                      setRegisterForm({ ...registerForm, email: event.target.value })
                    }
                    placeholder="you@example.com"
                  />
                </label>

                <label className="field">
                  <span>Password</span>
                  <input
                    type="password"
                    value={registerForm.password}
                    onChange={(event) =>
                      setRegisterForm({ ...registerForm, password: event.target.value })
                    }
                    placeholder="At least 6 characters"
                  />
                </label>

                <button type="submit" className="primary-button" disabled={submittingAuth}>
                  {submittingAuth ? "Creating account..." : "Create Account"}
                </button>
              </form>
            )}

            <div className="demo-credentials">
              <h2>Demo login</h2>
              <p>Email: demo@todo.app</p>
              <p>Password: password123</p>
            </div>
          </div>
        </div>
      </div>
    );
  }

  return (
    <div className="App">
      <div className="container">
        <header className="app-header">
          <div>
            <p className="eyebrow">Authenticated dashboard</p>
            <h1>To-Do List</h1>
            <p>Welcome back, {auth.user?.name || "there"}.</p>
          </div>
          <button type="button" className="secondary-button" onClick={handleLogout}>
            Log Out
          </button>
        </header>

        {authLoading && <div className="loading">Restoring your session...</div>}
        {error && <div className="error-message">{error}</div>}

        <div className="stats">
          <div className="stat-card">
            <h3>{stats.total}</h3>
            <p>Total Tasks</p>
          </div>
          <div className="stat-card">
            <h3>{stats.completed}</h3>
            <p>Completed</p>
          </div>
          <div className="stat-card">
            <h3>{stats.pending}</h3>
            <p>Pending</p>
          </div>
        </div>

        <section className="panel">
          <div className="panel-header">
            <h2>Tasks</h2>
            <p>Your authenticated task list</p>
          </div>

          <form onSubmit={handleAddTask} className="add-task-form">
            <input
              type="text"
              value={newTask}
              onChange={(event) => setNewTask(event.target.value)}
              placeholder="What needs to be done?"
              className="task-input"
            />
            <button type="submit" className="primary-button">
              Add Task
            </button>
          </form>

          {loading ? (
            <div className="loading">Loading tasks...</div>
          ) : (
            <div className="tasks-list">
              {tasks.length === 0 ? (
                <div className="empty-state">
                  <p>No tasks yet. Add your first task above.</p>
                </div>
              ) : (
                tasks.map((task) => (
                  <div
                    key={task.id}
                    className={`task-item ${task.completed ? "completed" : ""}`}
                  >
                    <input
                      type="checkbox"
                      checked={task.completed}
                      onChange={() => handleToggleTask(task.id)}
                      className="task-checkbox"
                    />
                    <span className="task-title">{task.title}</span>
                    <div className="task-date">
                      {new Date(task.createdAt).toLocaleDateString()}
                    </div>
                    <button
                      onClick={() => handleDeleteTask(task.id)}
                      className="delete-button"
                    >
                      Delete
                    </button>
                  </div>
                ))
              )}
            </div>
          )}
        </section>
      </div>
    </div>
  );
}

export default App;
