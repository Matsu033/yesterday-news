"use client";

import { useCallback, useEffect, useState } from "react";

import CompletionScreen from "@/components/CompletionScreen";
import NewsCard from "@/components/NewsCard";
import type { News, NewsListResponse } from "@/types/news";

const API_BASE_URL =
  process.env.NEXT_PUBLIC_API_BASE_URL ?? "http://localhost:8080";

const NEWS_API_URL = `${API_BASE_URL}/api/news`;
const REFRESH_API_URL = `${API_BASE_URL}/api/news/refresh`;
const LOGIN_API_URL = `${API_BASE_URL}/api/auth/login`;
const LOGOUT_API_URL = `${API_BASE_URL}/api/auth/logout`;
const REGISTER_API_URL = `${API_BASE_URL}/api/auth/register`;

type AuthMode = "login" | "register";

async function fetchNews(): Promise<News[] | null> {
  const response = await fetch(NEWS_API_URL, {
    method: "GET",
    cache: "no-store",
    credentials: "include",
  });

  if (response.status === 401) {
    return null;
  }

  if (!response.ok) {
    throw new Error(
      `ニュースの取得に失敗しました。ステータス: ${response.status}`,
    );
  }

  return response.json() as Promise<News[]>;
}

async function refreshNewsOnServer(): Promise<NewsListResponse | null> {
  const response = await fetch(REFRESH_API_URL, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    credentials: "include",
  });

  if (response.status === 401) {
    return null;
  }

  if (!response.ok) {
    throw new Error(
      `ニュースの更新に失敗しました。ステータス: ${response.status}`,
    );
  }

  return response.json() as Promise<NewsListResponse>;
}

async function login(
  username: string,
  password: string,
): Promise<void> {
  const response = await fetch(LOGIN_API_URL, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    credentials: "include",
    body: JSON.stringify({
      username,
      password,
    }),
  });

  if (!response.ok) {
    throw new Error("LOGIN_FAILED");
  }
}

async function logout(): Promise<void> {
  const response = await fetch(LOGOUT_API_URL, {
    method: "POST",
    credentials: "include",
  });

  if (!response.ok) {
    throw new Error(
      `ログアウトに失敗しました。ステータス: ${response.status}`,
    );
  }
}

async function registerUser(
  username: string,
  password: string,
  masterKey: string,
): Promise<void> {
  const response = await fetch(REGISTER_API_URL, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    credentials: "include",
    body: JSON.stringify({
      username,
      password,
      masterKey,
    }),
  });

  if (response.status === 409) {
    throw new Error("USERNAME_EXISTS");
  }

  if (response.status === 401) {
    throw new Error("INVALID_MASTER_KEY");
  }

  if (response.status === 400) {
    throw new Error("INVALID_INPUT");
  }

  if (!response.ok) {
    throw new Error(
      `REGISTER_FAILED_${response.status}`,
    );
  }
}

export default function Home() {
  const [newsList, setNewsList] = useState<News[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [isRefreshing, setIsRefreshing] = useState(false);
  const [isLoggedIn, setIsLoggedIn] = useState(false);
  const [isLoggingOut, setIsLoggingOut] = useState(false);

  const [authMode, setAuthMode] = useState<AuthMode>("login");

  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [masterKey, setMasterKey] = useState("");

  const [isLoggingIn, setIsLoggingIn] = useState(false);
  const [isRegistering, setIsRegistering] = useState(false);

  const [errorMessage, setErrorMessage] = useState("");
  const [successMessage, setSuccessMessage] = useState("");

  const [lastUpdatedAt, setLastUpdatedAt] = useState<Date | null>(
    null,
  );

  const loadNews = useCallback(async () => {
    const data = await fetchNews();

    if (data === null) {
      setIsLoggedIn(false);
      setNewsList([]);
      return;
    }

    setNewsList(data);
    setLastUpdatedAt(new Date());
    setIsLoggedIn(true);
    setErrorMessage("");
  }, []);

  useEffect(() => {
    let isCancelled = false;

    fetchNews()
      .then((data) => {
        if (isCancelled) {
          return;
        }

        if (data === null) {
          setIsLoggedIn(false);
          setNewsList([]);
          setErrorMessage("");
          return;
        }

        setNewsList(data);
        setLastUpdatedAt(new Date());
        setIsLoggedIn(true);
        setErrorMessage("");
      })
      .catch((error: unknown) => {
        if (isCancelled) {
          return;
        }

        console.error("ニュース取得エラー:", error);

        setErrorMessage(
          "ニュースを取得できません。Goサーバーが起動しているか確認してください。",
        );
      })
      .finally(() => {
        if (!isCancelled) {
          setIsLoading(false);
        }
      });

    return () => {
      isCancelled = true;
    };
  }, []);

  const handleLogin = useCallback(async () => {
    if (isLoggingIn) {
      return;
    }

    if (
      username.trim() === "" ||
      password.trim() === ""
    ) {
      setErrorMessage(
        "ユーザー名とパスワードを入力してください。",
      );
      return;
    }

    setIsLoggingIn(true);
    setErrorMessage("");
    setSuccessMessage("");

    try {
      await login(
        username.trim(),
        password,
      );

      await loadNews();

      setPassword("");
    } catch (error) {
      console.error("ログインエラー:", error);

      setErrorMessage(
        "ユーザー名またはパスワードが正しくありません。",
      );
    } finally {
      setIsLoggingIn(false);
    }
  }, [
    isLoggingIn,
    loadNews,
    password,
    username,
  ]);

  const handleRegister = useCallback(async () => {
    if (isRegistering) {
      return;
    }

    const trimmedUsername = username.trim();
    const trimmedMasterKey = masterKey.trim();

    if (
      trimmedUsername === "" ||
      password.trim() === "" ||
      trimmedMasterKey === ""
    ) {
      setErrorMessage(
        "ユーザー名、パスワード、Master Keyを入力してください。",
      );
      return;
    }

    if (trimmedUsername.length < 3) {
      setErrorMessage(
        "ユーザー名は3文字以上にしてください。",
      );
      return;
    }

    if (trimmedUsername.length > 50) {
      setErrorMessage(
        "ユーザー名は50文字以下にしてください。",
      );
      return;
    }

    if (password.length < 8) {
      setErrorMessage(
        "パスワードは8文字以上にしてください。",
      );
      return;
    }

    setIsRegistering(true);
    setErrorMessage("");
    setSuccessMessage("");

    try {
      await registerUser(
        trimmedUsername,
        password,
        trimmedMasterKey,
      );

      setAuthMode("login");

      setPassword("");
      setMasterKey("");

      setSuccessMessage(
        "ユーザー登録が完了しました。ログインしてください。",
      );
    } catch (error) {
      console.error("ユーザー登録エラー:", error);

      if (
        error instanceof Error &&
        error.message === "USERNAME_EXISTS"
      ) {
        setErrorMessage(
          "そのユーザー名は既に使用されています。",
        );
        return;
      }

      if (
        error instanceof Error &&
        error.message === "INVALID_MASTER_KEY"
      ) {
        setErrorMessage(
          "Master Keyが正しくありません。",
        );
        return;
      }

      if (
        error instanceof Error &&
        error.message === "INVALID_INPUT"
      ) {
        setErrorMessage(
          "入力内容を確認してください。",
        );
        return;
      }

      setErrorMessage(
        "ユーザー登録に失敗しました。",
      );
    } finally {
      setIsRegistering(false);
    }
  }, [
    isRegistering,
    masterKey,
    password,
    username,
  ]);

  const handleLogout = useCallback(async () => {
    if (isLoggingOut) {
      return;
    }

    setIsLoggingOut(true);
    setErrorMessage("");
    setSuccessMessage("");

    try {
      await logout();

      setIsLoggedIn(false);
      setNewsList([]);
      setLastUpdatedAt(null);

      setUsername("");
      setPassword("");
      setMasterKey("");

      setAuthMode("login");
    } catch (error) {
      console.error("ログアウトエラー:", error);

      setErrorMessage(
        "ログアウトに失敗しました。",
      );
    } finally {
      setIsLoggingOut(false);
    }
  }, [isLoggingOut]);

  const handleRefresh = useCallback(async () => {
    if (isRefreshing) {
      return;
    }

    setIsRefreshing(true);
    setErrorMessage("");

    try {
      const data = await refreshNewsOnServer();

      if (data === null) {
        setIsLoggedIn(false);
        setNewsList([]);
        return;
      }

      setNewsList(data.news);
      setLastUpdatedAt(new Date());
    } catch (error) {
      console.error("ニュース更新エラー:", error);

      setErrorMessage(
        "ニュースを更新できません。",
      );
    } finally {
      setIsRefreshing(false);
    }
  }, [isRefreshing]);

  const switchToLogin = useCallback(() => {
    setAuthMode("login");
    setPassword("");
    setMasterKey("");
    setErrorMessage("");
    setSuccessMessage("");
  }, []);

  const switchToRegister = useCallback(() => {
    setAuthMode("register");
    setPassword("");
    setMasterKey("");
    setErrorMessage("");
    setSuccessMessage("");
  }, []);

  if (isLoading) {
    return (
      <main className="flex h-dvh items-center justify-center bg-gray-950 text-white">
        <p>読み込んでいます...</p>
      </main>
    );
  }

  if (!isLoggedIn) {
    return (
      <main className="flex min-h-dvh items-center justify-center bg-gray-950 px-6 py-10 text-white">
        <div className="w-full max-w-sm space-y-6 rounded-2xl bg-gray-900 p-6 shadow-xl">
          <div className="space-y-2 text-center">
            <h1 className="text-2xl font-bold">
              Yesterday News
            </h1>

            <p className="text-sm text-gray-400">
              {authMode === "login"
                ? "ログインしてください"
                : "新しいユーザーを登録"}
            </p>
          </div>

          <div className="space-y-4">
            <div>
              <label
                htmlFor="username"
                className="mb-2 block text-sm text-gray-300"
              >
                ユーザー名
              </label>

              <input
                id="username"
                type="text"
                value={username}
                onChange={(event) =>
                  setUsername(event.target.value)
                }
                autoComplete="username"
                className="w-full rounded-lg border border-gray-700 bg-gray-950 px-4 py-3 outline-none transition focus:border-gray-500"
              />
            </div>

            <div>
              <label
                htmlFor="password"
                className="mb-2 block text-sm text-gray-300"
              >
                パスワード
              </label>

              <input
                id="password"
                type="password"
                value={password}
                onChange={(event) =>
                  setPassword(event.target.value)
                }
                autoComplete={
                  authMode === "login"
                    ? "current-password"
                    : "new-password"
                }
                onKeyDown={(event) => {
                  if (event.key !== "Enter") {
                    return;
                  }

                  if (authMode === "login") {
                    void handleLogin();
                    return;
                  }

                  void handleRegister();
                }}
                className="w-full rounded-lg border border-gray-700 bg-gray-950 px-4 py-3 outline-none transition focus:border-gray-500"
              />
            </div>

            {authMode === "register" && (
              <div>
                <label
                  htmlFor="masterKey"
                  className="mb-2 block text-sm text-gray-300"
                >
                  Master Key
                </label>

                <input
                  id="masterKey"
                  type="password"
                  value={masterKey}
                  onChange={(event) =>
                    setMasterKey(event.target.value)
                  }
                  autoComplete="off"
                  onKeyDown={(event) => {
                    if (event.key === "Enter") {
                      void handleRegister();
                    }
                  }}
                  className="w-full rounded-lg border border-gray-700 bg-gray-950 px-4 py-3 outline-none transition focus:border-gray-500"
                />

                <p className="mt-2 text-xs text-gray-500">
                  Master Keyを持っているユーザーのみ登録できます。
                </p>
              </div>
            )}

            {errorMessage && (
              <p className="text-sm text-red-400">
                {errorMessage}
              </p>
            )}

            {successMessage && (
              <p className="text-sm text-green-400">
                {successMessage}
              </p>
            )}

            {authMode === "login" ? (
              <button
                type="button"
                onClick={() => void handleLogin()}
                disabled={isLoggingIn}
                className="w-full rounded-lg bg-white px-4 py-3 font-semibold text-gray-950 transition hover:bg-gray-200 disabled:cursor-not-allowed disabled:opacity-60"
              >
                {isLoggingIn
                  ? "ログイン中..."
                  : "ログイン"}
              </button>
            ) : (
              <button
                type="button"
                onClick={() => void handleRegister()}
                disabled={isRegistering}
                className="w-full rounded-lg bg-white px-4 py-3 font-semibold text-gray-950 transition hover:bg-gray-200 disabled:cursor-not-allowed disabled:opacity-60"
              >
                {isRegistering
                  ? "登録中..."
                  : "ユーザー登録"}
              </button>
            )}

            {authMode === "login" ? (
              <button
                type="button"
                onClick={switchToRegister}
                className="w-full text-sm text-gray-400 transition hover:text-white"
              >
                新規登録はこちら
              </button>
            ) : (
              <button
                type="button"
                onClick={switchToLogin}
                className="w-full text-sm text-gray-400 transition hover:text-white"
              >
                ログイン画面に戻る
              </button>
            )}
          </div>
        </div>
      </main>
    );
  }

  if (newsList.length === 0) {
    return (
      <main className="flex h-dvh flex-col items-center justify-center gap-4 bg-gray-950 px-6 text-center text-white">
        <p>表示できるニュースがありません。</p>

        {errorMessage && (
          <p className="text-sm text-red-400">
            {errorMessage}
          </p>
        )}

        <div className="flex gap-3">
          <button
            type="button"
            onClick={() => void handleRefresh()}
            disabled={isRefreshing}
            className="rounded-full bg-white px-5 py-2 font-semibold text-gray-950 disabled:cursor-not-allowed disabled:opacity-60"
          >
            {isRefreshing
              ? "更新中..."
              : "ニュースを更新する"}
          </button>

          <button
            type="button"
            onClick={() => void handleLogout()}
            disabled={isLoggingOut}
            className="rounded-full bg-gray-800 px-5 py-2 font-semibold text-white disabled:cursor-not-allowed disabled:opacity-60"
          >
            {isLoggingOut
              ? "ログアウト中..."
              : "ログアウト"}
          </button>
        </div>
      </main>
    );
  }

  return (
    <main className="relative h-dvh snap-y snap-mandatory overflow-y-scroll scroll-smooth bg-gray-950">
      <div className="fixed right-4 top-4 z-50 flex items-center gap-2 rounded-full bg-black/60 px-3 py-2 text-xs text-white backdrop-blur">
        {errorMessage ? (
          <span className="text-red-300">
            更新に失敗しました
          </span>
        ) : lastUpdatedAt ? (
          <span>
            最終取得：
            {lastUpdatedAt.toLocaleTimeString(
              "ja-JP",
              {
                hour: "2-digit",
                minute: "2-digit",
              },
            )}
          </span>
        ) : (
          <span>取得中</span>
        )}

        <button
          type="button"
          onClick={() => void handleRefresh()}
          disabled={isRefreshing}
          className="rounded-full bg-white/20 px-2 py-1 transition hover:bg-white/30 disabled:cursor-not-allowed disabled:opacity-50"
        >
          {isRefreshing ? "更新中" : "更新"}
        </button>

        <button
          type="button"
          onClick={() => void handleLogout()}
          disabled={isLoggingOut}
          className="rounded-full bg-white/20 px-2 py-1 transition hover:bg-white/30 disabled:cursor-not-allowed disabled:opacity-50"
        >
          {isLoggingOut
            ? "ログアウト中"
            : "ログアウト"}
        </button>
      </div>

      {newsList.map((news, index) => (
        <NewsCard
          key={news.id}
          news={news}
          currentIndex={index + 1}
          totalCount={newsList.length}
        />
      ))}

      <CompletionScreen
        totalCount={newsList.length}
        firstNewsId={newsList[0].id}
      />
    </main>
  );
}