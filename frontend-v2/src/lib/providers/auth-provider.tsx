import * as React from "react";

import {
  AUTH_STORAGE_KEY,
  AUTH_VALIDATION_INTERVAL_MS,
  clearStoredAuthSession,
  type AuthUser,
  type StoredAuthSession,
  readStoredAuthSession,
  shouldValidateStoredAuthSession,
  validateStoredAuthSession,
  writeStoredAuthSession,
} from "~/lib/auth/storage";

type AuthContextValue = {
  user: AuthUser | null;
  token: string | null;
  hydrated: boolean;
  isAuthenticated: boolean;
  setSession: (session: { token: string; user: AuthUser }) => void;
  clearSession: () => void;
  validateSession: () => Promise<void>;
};

const AuthContext = React.createContext<AuthContextValue | null>(null);

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const [user, setUser] = React.useState<AuthUser | null>(null);
  const [token, setToken] = React.useState<string | null>(null);
  const [hydrated, setHydrated] = React.useState(false);
  const pendingValidation = React.useRef<StoredAuthSession | null>(null);

  const clearSession = React.useCallback(() => {
    pendingValidation.current = null;
    setUser(null);
    setToken(null);
    clearStoredAuthSession();
  }, []);

  const setSession = React.useCallback(
    (session: { token: string; user: AuthUser }) => {
      if (pendingValidation.current?.token !== session.token) {
        pendingValidation.current = null;
      }

      const nextSession = {
        token: session.token,
        user: session.user,
        lastValidatedAt: Date.now(),
      };

      setUser(session.user);
      setToken(session.token);
      writeStoredAuthSession(nextSession);
    },
    []
  );

  const validateSession = React.useCallback(
    async (force = false) => {
      const session = readStoredAuthSession();

      if (!session || pendingValidation.current?.token === session.token) {
        return;
      }
      if (!force && !shouldValidateStoredAuthSession(session)) {
        return;
      }

      pendingValidation.current = session;
      const result = await validateStoredAuthSession(session.token);

      if (pendingValidation.current !== session) {
        return;
      }
      pendingValidation.current = null;

      const currentSession = readStoredAuthSession();
      if (currentSession?.token !== session.token) {
        return;
      }

      if (result === "unauthorized") {
        clearSession();
      } else if (result === "valid") {
        writeStoredAuthSession({ ...currentSession, lastValidatedAt: Date.now() });
      }
    },
    [clearSession]
  );

  React.useEffect(() => {
    const session = readStoredAuthSession();

    if (session?.token) {
      setUser(session.user);
      setToken(session.token);
    }

    setHydrated(true);

    if (session?.token) {
      void validateSession(true);
    }
  }, [validateSession]);

  React.useEffect(() => {
    if (!hydrated) {
      return;
    }

    const handleStorage = (event: StorageEvent) => {
      if (event.key !== AUTH_STORAGE_KEY && event.key !== null) {
        return;
      }

      const nextSession = readStoredAuthSession();

      if (pendingValidation.current?.token !== nextSession?.token) {
        pendingValidation.current = null;
      }

      setUser(nextSession?.user ?? null);
      setToken(nextSession?.token ?? null);
    };

    const handleFocus = () => {
      void validateSession();
    };

    window.addEventListener("storage", handleStorage);
    window.addEventListener("focus", handleFocus);

    return () => {
      window.removeEventListener("storage", handleStorage);
      window.removeEventListener("focus", handleFocus);
    };
  }, [hydrated, validateSession]);

  React.useEffect(() => {
    if (!token) {
      return;
    }

    const interval = window.setInterval(() => {
      void validateSession(true);
    }, AUTH_VALIDATION_INTERVAL_MS);
    return () => window.clearInterval(interval);
  }, [token, validateSession]);

  const value = React.useMemo<AuthContextValue>(
    () => ({
      user,
      token,
      hydrated,
      isAuthenticated: Boolean(token && user),
      setSession,
      clearSession,
      validateSession,
    }),
    [clearSession, hydrated, setSession, token, user, validateSession]
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth() {
  const context = React.useContext(AuthContext);

  if (!context) {
    throw new Error("useAuth must be used inside AuthProvider");
  }

  return context;
}
