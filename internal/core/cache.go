package core

import (
	"errors"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"strings"
	"sync"

	"mintmail/internal/mailx"
)

var cacheMu sync.Mutex

// EnsureAttachment returns a local path for an attachment, re-downloading the message
// from the server if the cache evicted it.
func (c *Core) EnsureAttachment(id string) (string, error) {
	att, uid, folder, accountID, partIndex, err := c.Store.GetAttachment(id)
	if err != nil {
		return "", err
	}
	if att.LocalPath != "" {
		if _, err := os.Stat(att.LocalPath); err == nil {
			c.Store.TouchAttachment(id)
			return att.LocalPath, nil
		}
	}
	if uid == 0 || folder == "" {
		return "", errors.New("attachment is not cached and has no server copy")
	}
	a, err := c.Store.GetAccount(accountID)
	if err != nil {
		return "", err
	}
	lock := c.accountLock(accountID)
	lock.Lock()
	defer lock.Unlock()
	m, err := c.dial(a)
	if err != nil {
		return "", err
	}
	defer m.Close()
	raw, err := m.FetchRaw(folder, uid)
	if err != nil {
		return "", err
	}
	p, err := mailx.Parse(raw)
	if err != nil {
		return "", err
	}
	if partIndex >= len(p.Attachments) {
		return "", errors.New("attachment not found in message")
	}
	path := filepath.Join(c.Store.AttachmentDir(), att.ID+"-"+safeName(att.Filename))
	if err := os.WriteFile(path, p.Attachments[partIndex].Data, 0o600); err != nil {
		return "", err
	}
	_ = c.Store.SetAttachmentPath(id, path)
	go c.enforceCacheLimit()
	return path, nil
}

// enforceCacheLimit evicts least-recently-used attachment files above the configured cap.
// Files without a server copy (demo, locally sent) are never evicted.
func (c *Core) enforceCacheLimit() {
	cacheMu.Lock()
	defer cacheMu.Unlock()
	limit := int64(c.Settings().CacheLimitMB) << 20
	atts, err := c.Store.CachedAttachmentsLRU()
	if err != nil {
		return
	}
	var total int64
	for _, a := range atts {
		total += a.SizeBytes
	}
	for _, a := range atts {
		if total <= limit {
			return
		}
		_, uid, folder, _, _, err := c.Store.GetAttachment(a.ID)
		if err != nil || uid == 0 || folder == "" {
			continue
		}
		_ = os.Remove(a.LocalPath)
		_ = c.Store.SetAttachmentPath(a.ID, "")
		total -= a.SizeBytes
	}
}

// OpenPath opens a file with the OS default application.
func OpenPath(path string) error {
	var cmd *exec.Cmd
	switch goruntime.GOOS {
	case "darwin":
		cmd = exec.Command("open", path)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", path)
	default:
		cmd = exec.Command("xdg-open", path)
	}
	return cmd.Start()
}

func (c *Core) OpenAttachment(id string) error {
	p, err := c.EnsureAttachment(id)
	if err != nil {
		return err
	}
	return OpenPath(p)
}

func (c *Core) SaveAttachmentTo(id, dest string) error {
	p, err := c.EnsureAttachment(id)
	if err != nil {
		return err
	}
	in, err := os.Open(p)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dest)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// AssetHandler serves /att/<id> (attachment bytes, used for thumbnails and inline cid: images)
// and /draft-att?path= for composer previews.
func (c *Core) AssetHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if id, ok := strings.CutPrefix(r.URL.Path, "/att/"); ok {
			att, _, _, _, _, err := c.Store.GetAttachment(id)
			if err != nil {
				http.NotFound(w, r)
				return
			}
			p, err := c.EnsureAttachment(id)
			if err != nil {
				http.Error(w, err.Error(), http.StatusNotFound)
				return
			}
			w.Header().Set("Content-Type", att.MimeType)
			w.Header().Set("Cache-Control", "private, max-age=86400")
			w.Header().Set("Content-Security-Policy", "sandbox")
			http.ServeFile(w, r, p)
			return
		}
		if r.URL.Path == "/draft-att" {
			p := filepath.Clean(r.URL.Query().Get("path"))
			root := filepath.Join(c.Store.Dir, "drafts") + string(filepath.Separator)
			if !strings.HasPrefix(p, root) {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Security-Policy", "sandbox")
			http.ServeFile(w, r, p)
			return
		}
		http.NotFound(w, r)
	})
}
