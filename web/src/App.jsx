import { useEffect, useMemo, useRef, useState } from "react";

function decodeToken(token) {
  if (!token) return null;
  try {
    const payload = token.split(".")[1];
    return JSON.parse(atob(payload.replace(/-/g, "+").replace(/_/g, "/")));
  } catch {
    return null;
  }
}

function formatDate(value) {
  if (!value) return "";
  return new Intl.DateTimeFormat("zh-CN", {
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
  }).format(new Date(value));
}

async function parseResponse(res, fallbackMessage) {
  const body = await res.json().catch(() => ({}));
  if (!res.ok || body.code >= 400) {
    throw new Error(body.message || fallbackMessage);
  }
  return body.data;
}

function emptyEditor() {
  return {
    title: "",
    description: "",
    cover_image: "",
    status: "draft",
    content: "",
  };
}

export default function App() {
  const [token, setToken] = useState(localStorage.getItem("token") || "");
  const [authMode, setAuthMode] = useState("login");
  const [authForm, setAuthForm] = useState({ username: "", password: "" });
  const [filters, setFilters] = useState({ keyword: "", status: "" });
  const [articles, setArticles] = useState([]);
  const [selectedArticle, setSelectedArticle] = useState(null);
  const [comments, setComments] = useState([]);
  const [editorOpen, setEditorOpen] = useState(false);
  const [editingArticle, setEditingArticle] = useState(null);
  const [editor, setEditor] = useState(emptyEditor());
  const [commentText, setCommentText] = useState("");
  const [toast, setToast] = useState("");
  const [uploading, setUploading] = useState(false);
  const fileInputRef = useRef(null);

  const user = useMemo(() => decodeToken(token), [token]);

  useEffect(() => {
    loadArticles().catch(showError);
  }, []);

  useEffect(() => {
    if (!toast) return;
    const timer = window.setTimeout(() => setToast(""), 2600);
    return () => window.clearTimeout(timer);
  }, [toast]);

  function showToast(message) {
    setToast(message);
  }

  function showError(err) {
    setToast(err.message || "操作失败");
  }

  async function request(path, options = {}) {
    const headers = {
      "Content-Type": "application/json",
      ...(options.headers || {}),
    };
    if (token) {
      headers.Authorization = `Bearer ${token}`;
    }

    const res = await fetch(path, { ...options, headers });
    return parseResponse(res, "请求失败");
  }

  async function uploadImage(file) {
    const formData = new FormData();
    formData.append("image", file);

    const headers = {};
    if (token) {
      headers.Authorization = `Bearer ${token}`;
    }

    const res = await fetch("/upload", {
      method: "POST",
      headers,
      body: formData,
    });
    return parseResponse(res, "上传失败");
  }

  function canManageArticle(article) {
    if (!user || !article) return false;
    return user.role === "admin" || user.user_id === article.user_id;
  }

  function canManageComment(comment) {
    if (!user || !comment) return false;
    return user.role === "admin" || user.user_id === comment.user_id;
  }

  async function loadArticles(nextFilters = filters) {
    const params = new URLSearchParams();
    if (nextFilters.keyword.trim()) params.set("keyword", nextFilters.keyword.trim());
    if (nextFilters.status) params.set("status", nextFilters.status);

    const data = await request(`/articles?${params.toString()}`);
    setArticles(data?.list || []);
  }

  async function selectArticle(id) {
    const [article, list] = await Promise.all([
      request(`/articles/${id}`),
      request(`/articles/${id}/comments`),
    ]);
    setSelectedArticle(article);
    setComments(list || []);
    setEditingArticle(null);
    setEditorOpen(false);
  }

  async function submitAuth(event) {
    event.preventDefault();
    const payload = {
      username: authForm.username.trim(),
      password: authForm.password,
    };

    if (authMode === "register") {
      await request("/register", {
        method: "POST",
        body: JSON.stringify(payload),
      });
      showToast("注册成功，请登录");
      setAuthMode("login");
      return;
    }

    const nextToken = await request("/login", {
      method: "POST",
      body: JSON.stringify(payload),
    });
    localStorage.setItem("token", nextToken);
    setToken(nextToken);
    showToast("登录成功");
  }

  function logout() {
    localStorage.removeItem("token");
    setToken("");
    setSelectedArticle(null);
    setComments([]);
    setEditingArticle(null);
    setEditorOpen(false);
  }

  function startNewArticle() {
    if (!user) {
      showToast("请先登录");
      return;
    }
    setEditingArticle(null);
    setEditor(emptyEditor());
    setEditorOpen(true);
  }

  function startEditArticle() {
    if (!selectedArticle) return;
    setEditingArticle(selectedArticle);
    setEditorOpen(true);
    setEditor({
      title: selectedArticle.title || "",
      description: selectedArticle.description || "",
      cover_image: selectedArticle.cover_image || "",
      status: selectedArticle.status || "draft",
      content: selectedArticle.content || "",
    });
  }

  function cancelEdit() {
    setEditingArticle(null);
    setEditor(emptyEditor());
    setEditorOpen(false);
  }

  async function saveArticle(event) {
    event.preventDefault();
    const payload = {
      title: editor.title.trim(),
      description: editor.description.trim(),
      cover_image: editor.cover_image.trim(),
      status: editor.status,
      content: editor.content.trim(),
    };

    const article = await request(
      editingArticle ? `/articles/${editingArticle.id}` : "/articles",
      {
        method: editingArticle ? "PUT" : "POST",
        body: JSON.stringify(payload),
      },
    );

    showToast("文章已保存");
    await loadArticles();
    await selectArticle(article.id);
  }

  async function deleteArticle() {
    if (!selectedArticle) return;
    if (!window.confirm("确定删除这篇文章吗？")) return;

    await request(`/articles/${selectedArticle.id}`, { method: "DELETE" });
    setSelectedArticle(null);
    setComments([]);
    showToast("文章已删除");
    await loadArticles();
  }

  async function uploadCover() {
    if (!user) {
      showToast("请先登录");
      return;
    }

    const file = fileInputRef.current?.files?.[0];
    if (!file) {
      showToast("请先选择图片");
      return;
    }

    setUploading(true);
    try {
      const data = await uploadImage(file);
      setEditor((current) => ({ ...current, cover_image: data.url }));
      showToast("封面已上传");
    } finally {
      setUploading(false);
    }
  }

  async function createComment(event) {
    event.preventDefault();
    if (!selectedArticle) return;

    await request(`/articles/${selectedArticle.id}/comments`, {
      method: "POST",
      body: JSON.stringify({ content: commentText.trim() }),
    });
    setCommentText("");
    showToast("评论已发送");
    await selectArticle(selectedArticle.id);
  }

  async function deleteComment(id) {
    await request(`/comments/${id}`, { method: "DELETE" });
    showToast("评论已删除");
    await selectArticle(selectedArticle.id);
  }

  function wrap(fn) {
    return async (...args) => {
      try {
        await fn(...args);
      } catch (err) {
        showError(err);
      }
    };
  }

  return (
    <main className="app-shell">
      <Sidebar
        authMode={authMode}
        setAuthMode={setAuthMode}
        authForm={authForm}
        setAuthForm={setAuthForm}
        filters={filters}
        setFilters={setFilters}
        user={user}
        onAuthSubmit={wrap(submitAuth)}
        onLogout={logout}
        onSearch={wrap(() => loadArticles(filters))}
      />

      <section className="content">
        <header className="topbar">
          <div>
            <h2>文章</h2>
            <p>{articles.length} 篇</p>
          </div>
          <button className="primary-btn" type="button" disabled={!user} onClick={startNewArticle}>
            新建文章
          </button>
        </header>

        <div className="workspace">
          <ArticleList
            articles={articles}
            selectedArticle={selectedArticle}
            onSelect={(id) => wrap(() => selectArticle(id))()}
          />

          <section className="article-detail">
            {editorOpen ? (
              <Editor
                editor={editor}
                setEditor={setEditor}
                editingArticle={editingArticle}
                fileInputRef={fileInputRef}
                uploading={uploading}
                onUploadCover={wrap(uploadCover)}
                onCancel={cancelEdit}
                onSave={wrap(saveArticle)}
              />
            ) : selectedArticle ? (
              <ArticleDetail
                article={selectedArticle}
                comments={comments}
                user={user}
                commentText={commentText}
                setCommentText={setCommentText}
                canManageArticle={canManageArticle}
                canManageComment={canManageComment}
                onEdit={startEditArticle}
                onDelete={wrap(deleteArticle)}
                onCreateComment={wrap(createComment)}
                onDeleteComment={(id) => wrap(() => deleteComment(id))()}
              />
            ) : (
              <EmptyState />
            )}
          </section>
        </div>
      </section>

      {toast ? <div className="toast">{toast}</div> : null}
    </main>
  );
}

function Sidebar(props) {
  const {
    authMode,
    setAuthMode,
    authForm,
    setAuthForm,
    filters,
    setFilters,
    user,
    onAuthSubmit,
    onLogout,
    onSearch,
  } = props;

  return (
    <aside className="sidebar">
      <div className="brand">
        <span className="brand-mark">G</span>
        <div>
          <h1>Go Blog</h1>
          <p>{user ? `${user.username} · ${user.role}` : "未登录"}</p>
        </div>
      </div>

      {user ? (
        <section className="panel">
          <button className="ghost-btn" type="button" onClick={onLogout}>
            退出登录
          </button>
        </section>
      ) : (
        <section className="panel">
          <div className="tabs" role="tablist">
            <button
              className={`tab ${authMode === "login" ? "active" : ""}`}
              type="button"
              onClick={() => setAuthMode("login")}
            >
              登录
            </button>
            <button
              className={`tab ${authMode === "register" ? "active" : ""}`}
              type="button"
              onClick={() => setAuthMode("register")}
            >
              注册
            </button>
          </div>
          <form className="stack" onSubmit={onAuthSubmit}>
            <label>
              用户名
              <input
                autoComplete="username"
                required
                value={authForm.username}
                onChange={(event) => setAuthForm({ ...authForm, username: event.target.value })}
              />
            </label>
            <label>
              密码
              <input
                type="password"
                autoComplete="current-password"
                required
                value={authForm.password}
                onChange={(event) => setAuthForm({ ...authForm, password: event.target.value })}
              />
            </label>
            <button className="primary-btn" type="submit">
              {authMode === "login" ? "登录" : "注册"}
            </button>
          </form>
        </section>
      )}

      <section className="filters">
        <label>
          搜索
          <input
            placeholder="标题或描述"
            value={filters.keyword}
            onChange={(event) => setFilters({ ...filters, keyword: event.target.value })}
          />
        </label>
        <label>
          状态
          <select
            value={filters.status}
            onChange={(event) => setFilters({ ...filters, status: event.target.value })}
          >
            <option value="">全部</option>
            <option value="published">已发布</option>
            <option value="draft">草稿</option>
          </select>
        </label>
        <button className="ghost-btn" type="button" onClick={onSearch}>
          筛选
        </button>
      </section>
    </aside>
  );
}

function ArticleList({ articles, selectedArticle, onSelect }) {
  if (articles.length === 0) {
    return (
      <section className="article-list" aria-label="文章列表">
        <div className="article-item">
          <h3>暂无文章</h3>
          <p>登录后可以创建第一篇文章。</p>
        </div>
      </section>
    );
  }

  return (
    <section className="article-list" aria-label="文章列表">
      {articles.map((article) => (
        <button
          key={article.id}
          type="button"
          className={`article-item ${selectedArticle?.id === article.id ? "active" : ""}`}
          onClick={() => onSelect(article.id)}
        >
          <span className="status-pill">{article.status}</span>
          <h3>{article.title}</h3>
          <p>{article.description || "无描述"}</p>
          <p>{formatDate(article.created_at)}</p>
        </button>
      ))}
    </section>
  );
}

function EmptyState() {
  return (
    <div className="empty-state">
      <h3>选择一篇文章</h3>
      <p>或新建一篇文章开始编辑。</p>
    </div>
  );
}

function ArticleDetail(props) {
  const {
    article,
    comments,
    user,
    commentText,
    setCommentText,
    canManageArticle,
    canManageComment,
    onEdit,
    onDelete,
    onCreateComment,
    onDeleteComment,
  } = props;
  const canManage = canManageArticle(article);

  return (
    <article className="detail-view">
      <div className="detail-header">
        <div>
          <span className="status-pill">{article.status}</span>
          <h2>{article.title}</h2>
          <p>
            作者 {article.username || `#${article.user_id}`} · {formatDate(article.created_at)}
          </p>
        </div>
        {canManage ? (
          <div className="actions">
            <button className="ghost-btn" type="button" onClick={onEdit}>
              编辑
            </button>
            <button className="danger-btn" type="button" onClick={onDelete}>
              删除
            </button>
          </div>
        ) : null}
      </div>

      <p className="description">{article.description || ""}</p>
      {article.cover_image ? <img className="cover" src={article.cover_image} alt="" /> : null}
      <div className="article-body">{article.content}</div>

      <section className="comments">
        <div className="section-heading">
          <h3>评论</h3>
          <span>{comments.length} 条</span>
        </div>
        {user ? (
          <form className="comment-form" onSubmit={onCreateComment}>
            <textarea
              rows="3"
              placeholder="写下评论"
              required
              value={commentText}
              onChange={(event) => setCommentText(event.target.value)}
            />
            <button className="primary-btn" type="submit">
              发送
            </button>
          </form>
        ) : null}
        <CommentList comments={comments} canManageComment={canManageComment} onDeleteComment={onDeleteComment} />
      </section>
    </article>
  );
}

function CommentList({ comments, canManageComment, onDeleteComment }) {
  if (comments.length === 0) {
    return (
      <div className="comment-list">
        <div className="comment">
          <p>暂无评论</p>
        </div>
      </div>
    );
  }

  return (
    <div className="comment-list">
      {comments.map((comment) => (
        <CommentItem
          key={comment.id}
          comment={comment}
          canManageComment={canManageComment}
          onDeleteComment={onDeleteComment}
        />
      ))}
    </div>
  );
}

function CommentItem({ comment, canManageComment, onDeleteComment, isReply = false }) {
  return (
    <div className={isReply ? "comment reply" : "comment"}>
      <div className="comment-meta">
        <span>
          用户 #{comment.user_id} · {formatDate(comment.created_at)}
        </span>
        {canManageComment(comment) ? (
          <button className="danger-btn" type="button" onClick={() => onDeleteComment(comment.id)}>
            删除
          </button>
        ) : null}
      </div>
      <p>{comment.content}</p>
      {(comment.replies || []).map((reply) => (
        <CommentItem
          key={reply.id}
          comment={reply}
          canManageComment={canManageComment}
          onDeleteComment={onDeleteComment}
          isReply
        />
      ))}
    </div>
  );
}

function Editor(props) {
  const {
    editor,
    setEditor,
    editingArticle,
    fileInputRef,
    uploading,
    onUploadCover,
    onCancel,
    onSave,
  } = props;

  function updateField(field, value) {
    setEditor({ ...editor, [field]: value });
  }

  return (
    <form className="editor" onSubmit={onSave}>
      <div className="section-heading">
        <h3>{editingArticle ? "编辑文章" : "新建文章"}</h3>
        <button className="ghost-btn" type="button" onClick={onCancel}>
          取消
        </button>
      </div>
      <label>
        标题
        <input required value={editor.title} onChange={(event) => updateField("title", event.target.value)} />
      </label>
      <label>
        描述
        <input value={editor.description} onChange={(event) => updateField("description", event.target.value)} />
      </label>
      <label>
        封面图 URL
        <input value={editor.cover_image} onChange={(event) => updateField("cover_image", event.target.value)} />
      </label>
      <div className="upload-row">
        <label className="file-picker">
          选择本地图片
          <input ref={fileInputRef} type="file" accept="image/*" />
        </label>
        <button className="ghost-btn" type="button" disabled={uploading} onClick={onUploadCover}>
          {uploading ? "上传中" : "上传封面"}
        </button>
      </div>
      {editor.cover_image ? <img className="cover-preview" src={editor.cover_image} alt="" /> : null}
      <label>
        状态
        <select value={editor.status} onChange={(event) => updateField("status", event.target.value)}>
          <option value="draft">草稿</option>
          <option value="published">已发布</option>
        </select>
      </label>
      <label>
        正文
        <textarea
          rows="12"
          required
          value={editor.content}
          onChange={(event) => updateField("content", event.target.value)}
        />
      </label>
      <button className="primary-btn" type="submit">
        保存
      </button>
    </form>
  );
}
