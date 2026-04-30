import { useState, useEffect } from "react";
import { useParams, useNavigate, Link } from "react-router-dom";

const SHORT_DOMAIN = "camble.io";

export default function LinkDetail() {
  const { id } = useParams();
  const navigate = useNavigate();
  const [link, setLink] = useState(null);
  const [clicks, setClicks] = useState([]);
  const [loading, setLoading] = useState(true);
  const [confirmDelete, setConfirmDelete] = useState(false);

  useEffect(() => {
    fetchDetail();
  }, [id]);

  async function fetchDetail() {
    setLoading(true);
    const res = await fetch(`/api/links/${id}`);
    if (!res.ok) {
      navigate("/");
      return;
    }
    const data = await res.json();
    setLink(data.link);
    setClicks(data.clicks);
    setLoading(false);
  }

  async function handleDelete() {
    await fetch(`/api/links/${id}`, { method: "DELETE" });
    navigate("/");
  }

  if (loading) return <p className="loading">Loading...</p>;
  if (!link) return null;

  return (
    <div>
      <Link to="/" className="back-link">
        &larr; Back to links
      </Link>

      <div className="detail-header">
        <h2>
          {SHORT_DOMAIN}/{link.code}
        </h2>
        <div className="detail-url">{link.url}</div>
        <div className="detail-stats">
          <span>
            <span className="stat-label">Clicks:</span>
            <span className="stat-value">{link.click_count}</span>
          </span>
          <span>
            <span className="stat-label">Created:</span>
            <span className="stat-value">
              {new Date(link.created_at).toLocaleDateString()}
            </span>
          </span>
        </div>
        <div className="detail-actions">
          {!confirmDelete ? (
            <button
              className="btn btn-danger"
              onClick={() => setConfirmDelete(true)}
            >
              Delete
            </button>
          ) : (
            <div className="confirm-delete">
              <span>Are you sure?</span>
              <button className="btn btn-danger" onClick={handleDelete}>
                Yes, delete
              </button>
              <button className="btn" onClick={() => setConfirmDelete(false)}>
                Cancel
              </button>
            </div>
          )}
        </div>
      </div>

      <div className="clicks-section">
        <h3>Recent Clicks</h3>
        {clicks.length === 0 ? (
          <p className="empty">No clicks yet.</p>
        ) : (
          <table className="links-table">
            <thead>
              <tr>
                <th>Time</th>
                <th>Referrer</th>
              </tr>
            </thead>
            <tbody>
              {clicks.map((click) => (
                <tr key={click.id}>
                  <td>{new Date(click.clicked_at).toLocaleString()}</td>
                  <td>{click.referrer || "Direct"}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>
    </div>
  );
}
