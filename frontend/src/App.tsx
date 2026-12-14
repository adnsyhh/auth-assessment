import { useEffect, useState } from "react";
import {
  ShieldCheck,
  LogOut,
  Users,
  User,
  Lock,
  Mail,
  UserRound,
  RefreshCw,
  Eye,
  EyeOff,
} from "lucide-react";
import { api } from "./services/api";
import "./App.css";

type UserData = {
  id: string;
  email: string;
  username: string;
  role: string;
  is_online: boolean;
  created_at: string;
};

function App() {
  const [user, setUser] = useState<UserData | null>(null);
  const [users, setUsers] = useState<UserData[]>([]);
  const [page, setPage] = useState<"login" | "register">("login");
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState("");
  const [showPassword, setShowPassword] = useState(false);

  const [form, setForm] = useState({
    login: "",
    email: "",
    username: "",
    password: "",
  });

  async function loadProfile() {
    try {
      const data = await api.getProfile();
      setUser(data.user);
    } catch {
      setUser(null);
    } finally {
      setLoading(false);
    }
  }

  async function loadUsers() {
    try {
      const data = await api.getUsers();
      setUsers(data.users);
    } catch (error) {
      setMessage((error as Error).message);
    }
  }

  useEffect(() => {
    loadProfile();
  }, []);

  useEffect(() => {
    if (user?.role === "admin") {
      loadUsers();
    }
  }, [user]);

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setBusy(true);
    setMessage("");

    try {
      if (page === "register") {
        await api.register({
          email: form.email,
          username: form.username,
          password: form.password,
        });

        setMessage("Registration successful. Please login.");
        setPage("login");
      } else {
        await api.login({
          login: form.login,
          password: form.password,
        });

        await loadProfile();
      }
    } catch (error) {
      setMessage((error as Error).message);
    } finally {
      setBusy(false);
    }
  }

  async function handleLogout() {
    try {
      await api.logout();
    } finally {
      setUser(null);
      setUsers([]);
      setPage("login");
      setMessage("You have been logged out.");
    }
  }

  async function handleForceLogout(userId: string) {
    if (!confirm("Force logout all sessions for this user?")) return;

    try {
      await api.forceLogout(userId);
      setMessage("All user sessions have been revoked.");
    } catch (error) {
      setMessage((error as Error).message);
    }
  }

  if (loading) {
    return <div className="loading">Loading application...</div>;
  }

  if (!user) {
    return (
      <main className="auth-layout">
        <section className="auth-card">
          <div className="brand">
            <ShieldCheck size={34} />
            <span>SecureAuth</span>
          </div>

          <h1>{page === "login" ? "Welcome back" : "Create account"}</h1>
          <p className="subtitle">
            {page === "login"
              ? "Sign in to access your account."
              : "Create your account to get started."}
          </p>

          {message && <div className="message">{message}</div>}

          <form onSubmit={handleSubmit}>
            {page === "register" ? (
              <>
                <label>Email</label>
                <div className="input-wrapper">
                  <Mail size={18} />
                  <input
                    type="email"
                    placeholder="you@example.com"
                    required
                    value={form.email}
                    onChange={(e) =>
                      setForm({ ...form, email: e.target.value })
                    }
                  />
                </div>

                <label>Username</label>
                <div className="input-wrapper">
                  <UserRound size={18} />
                  <input
                    placeholder="Your username"
                    required
                    value={form.username}
                    onChange={(e) =>
                      setForm({ ...form, username: e.target.value })
                    }
                  />
                </div>
              </>
            ) : (
              <>
                <label>Email or Username</label>
                <div className="input-wrapper">
                  <User size={18} />
                  <input
                    placeholder="Enter email or username"
                    required
                    value={form.login}
                    onChange={(e) =>
                      setForm({ ...form, login: e.target.value })
                    }
                  />
                </div>
              </>
            )}

            <label>Password</label>
            <div className="input-wrapper">
              <Lock size={18} />
              <input
                type={showPassword ? "text" : "password"}
                placeholder="Enter your password"
                required
                value={form.password}
                onChange={(e) => setForm({ ...form, password: e.target.value })}
              />

              <button
                type="button"
                className="password-toggle"
                onClick={() => setShowPassword(!showPassword)}
                aria-label={showPassword ? "Hide password" : "Show password"}
              >
                {showPassword ? <EyeOff size={18} /> : <Eye size={18} />}
              </button>
            </div>

            <button className="primary-button" disabled={busy}>
              {busy
                ? "Please wait..."
                : page === "login"
                  ? "Sign In"
                  : "Create Account"}
            </button>
          </form>

          <p className="switch-page">
            {page === "login"
              ? "Don't have an account?"
              : "Already have an account?"}
            <button
              className="text-button"
              onClick={() => {
                setPage(page === "login" ? "register" : "login");
                setMessage("");
                setShowPassword(false);
              }}
            >
              {page === "login" ? " Register" : " Login"}
            </button>
          </p>
        </section>
      </main>
    );
  }

  return (
    <main className="dashboard">
      <header className="topbar">
        <div className="brand">
          <ShieldCheck size={30} />
          <span>SecureAuth</span>
        </div>

        <button className="logout-button" onClick={handleLogout}>
          <LogOut size={17} /> Logout
        </button>
      </header>

      <section className="content">
        <div className="welcome">
          <div>
            <p className="eyebrow">DASHBOARD</p>
            <h1>Welcome, {user.username}!</h1>
            <p className="subtitle">Manage your account and sessions.</p>
          </div>
          <span className={`role-badge ${user.role}`}>
            {user.role.toUpperCase()}
          </span>
        </div>

        {message && <div className="message">{message}</div>}

        <section className="profile-card">
          <div className="section-heading">
            <User size={21} />
            <h2>My Profile</h2>
          </div>

          <div className="profile-grid">
            <div>
              <span>Email</span>
              <strong>{user.email}</strong>
            </div>
            <div>
              <span>Username</span>
              <strong>{user.username}</strong>
            </div>
            <div>
              <span>Account Role</span>
              <strong>{user.role}</strong>
            </div>
            <div>
              <span>User ID</span>
              <strong className="user-id">{user.id}</strong>
            </div>
          </div>
        </section>

        {user.role === "admin" && (
          <section className="profile-card">
            <div className="section-heading">
              <Users size={21} />
              <h2>User Management</h2>
              <button className="refresh-button" onClick={loadUsers}>
                <RefreshCw size={16} />
              </button>
            </div>

            <div className="table-container">
              <table>
                <thead>
                  <tr>
                    <th>User</th>
                    <th>Email</th>
                    <th>Role</th>
                    <th>Status</th>
                    <th>Action</th>
                  </tr>
                </thead>
                <tbody>
                  {users.map((item) => (
                    <tr key={item.id}>
                      <td>{item.username}</td>
                      <td>{item.email}</td>
                      <td>
                        <span className={`role-badge ${item.role}`}>
                          {item.role}
                        </span>
                      </td>
                      <td>
                        <span
                          className={`status-badge ${item.is_online ? "online" : "offline"}`}
                        >
                          <span className="status-dot"></span>
                          {item.is_online ? "Online" : "Offline"}
                        </span>
                      </td>
                      <td>
                        {item.role !== "admin" ? (
                          <button
                            className="force-button"
                            onClick={() => handleForceLogout(item.id)}
                          >
                            Force Logout
                          </button>
                        ) : (
                          <span className="muted">Protected</span>
                        )}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </section>
        )}
      </section>
    </main>
  );
}

export default App;
