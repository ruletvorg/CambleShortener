import { useState, useEffect } from "react";
import { useNavigate } from "react-router-dom";

const SHORT_DOMAIN = "camble.io";

export default function LinksList() {
  const [links, setLinks] = useState([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [url, setUrl] = useState("");
  const [created, setCreated] = useState(null);
  const [copied, setCopied] = useState(false);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(true);
  const navigate = useNavigate();
  const perPage = 20;

  useEffect(() => {
    fetchLinks();
  }, [page]);

  async function fetchLinks() {
    setLoading(true);
    const res = await fetch(`/api/links?page=${page}&per_page=${perPage}`);
    const data = await res.json();
    setLinks(data.links);
    setTotal(data.total);
    setLoading(false);
  }

  async function handleSubmit(e) {
    e.preventDefault();
    setError("");
    setCreated(null);
    setCopied(false);

    const res = await fetch("/api/links", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ url }),
    });

    if (!res.ok) {
      const data = await res.json().catch(() => ({}));
      setError(data.error || "Failed to create link");
      return;
    }

    const link = await res.json();
    setCreated(link);
    setUrl("");
    fetchLinks();
  }

  function copyToClipboard(code) {
    navigator.clipboard.writeText(`https://${SHORT_DOMAIN}/${code}`);
    setCopied(true);
    setTimeout(() => setCopied(false), 2000);
  }

  function truncate(str, len) {
    return str.length > len ? str.slice(0, len) + "..." : str;
  }

  const totalPages = Math.ceil(total / perPage);

  return (
    <div>
      <form className="create-form" onSubmit={handleSubmit}>
        <input
          type="text"
          value={url}
          onChange={(e) => setUrl(e.target.value)}
          placeholder="Paste a long URL here..."
          className="url-input"
        />
        <button type="submit" className="btn btn-primary">
          Shorten
        </button>
      </form>

      {error && <div className="error">{error}</div>}

      {created && (
        <div className="created-link">
          <span className="short-url">
            https://{SHORT_DOMAIN}/{created.code}
          </span>
          <button
            className="btn btn-copy"
            onClick={() => copyToClipboard(created.code)}
          >
            {copied ? "Copied!" : "Copy"}
          </button>
        </div>
      )}

      {loading ? (
        <p className="loading">Loading...</p>
      ) : links.length === 0 ? (
        <p className="empty">No links yet. Create your first one above.</p>
      ) : (
        <>
          <table className="links-table">
            <thead>
              <tr>
                <th>Short URL</th>
                <th>Destination</th>
                <th>Clicks</th>
                <th>Created</th>
              </tr>
            </thead>
            <tbody>
              {links.map((link) => (
                <tr key={link.id} onClick={() => navigate(`/links/${link.id}`)}>
                  <td className="mono">
                    {SHORT_DOMAIN}/{link.code}
                  </td>
                  <td title={link.url}>{truncate(link.url, 60)}</td>
                  <td>{link.click_count}</td>
                  <td>{new Date(link.created_at).toLocaleDateString()}</td>
                </tr>
              ))}
            </tbody>
          </table>

          {totalPages > 1 && (
            <div className="pagination">
              <button
                className="btn"
                disabled={page <= 1}
                onClick={() => setPage(page - 1)}
              >
                Prev
              </button>
              <span>
                Page {page} of {totalPages}
              </span>
              <button
                className="btn"
                disabled={page >= totalPages}
                onClick={() => setPage(page + 1)}
              >
                Next
              </button>
            </div>
          )}
        </>
      )}
    </div>
  );
}
