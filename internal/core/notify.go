package core

import (
	"context"
	"fmt"
	"log"
	netmail "net/mail"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"chatmail/internal/mailx"
	"chatmail/internal/store"
)

type notifier struct {
	c         *Core
	ctx       context.Context
	available bool
	mu        sync.Mutex
	recent    map[string]*notifGroup // conversation → group within the 5-minute window
}

type notifGroup struct {
	first time.Time
	last  time.Time
	count int
}

func newNotifier(c *Core) *notifier { return &notifier{c: c, recent: map[string]*notifGroup{}} }

func (n *notifier) init(ctx context.Context) {
	n.ctx = ctx
	defer func() {
		// Notification support depends on packaging (e.g. a signed bundle on macOS); never crash over it.
		if r := recover(); r != nil {
			log.Println("notifications unavailable:", r)
			n.available = false
		}
	}()
	if err := runtime.InitializeNotifications(ctx); err != nil {
		log.Println("notifications unavailable:", err)
		return
	}
	n.available = runtime.IsNotificationAvailable(ctx)
	if n.available {
		go func() {
			defer func() { _ = recover() }()
			if ok, _ := runtime.CheckNotificationAuthorization(ctx); !ok {
				_, _ = runtime.RequestNotificationAuthorization(ctx)
			}
		}()
		runtime.OnNotificationResponse(ctx, func(r runtime.NotificationResult) {
			if r.Error != nil {
				return
			}
			conv, _ := r.Response.UserInfo["conversationId"].(string)
			runtime.WindowShow(ctx)
			runtime.WindowUnminimise(ctx)
			n.c.emit("notification:open", conv)
		})
	}
}

// inDND reports whether Do Not Disturb currently suppresses notifications.
func inDND(s Settings, now time.Time) bool {
	if s.DND {
		return true
	}
	if s.DNDUntil > 0 && now.UnixMilli() < s.DNDUntil {
		return true
	}
	if !s.DNDScheduled {
		return false
	}
	start, err1 := time.Parse("15:04", s.DNDStart)
	end, err2 := time.Parse("15:04", s.DNDEnd)
	if err1 != nil || err2 != nil {
		return false
	}
	mins := now.Hour()*60 + now.Minute()
	sm, em := start.Hour()*60+start.Minute(), end.Hour()*60+end.Minute()
	if sm <= em {
		return mins >= sm && mins < em
	}
	return mins >= sm || mins < em // window crosses midnight
}

func (n *notifier) newMail(a store.Account, convID, sender, subject, snippet string) {
	s := n.c.Settings()
	if !s.NotificationsEnabled || inDND(s, time.Now()) {
		return
	}
	n.mu.Lock()
	now := time.Now()
	g := n.recent[convID]
	if g == nil || now.Sub(g.last) > 5*time.Minute {
		g = &notifGroup{first: now}
		n.recent[convID] = g
	}
	g.count++
	g.last = now
	count := g.count
	n.mu.Unlock()

	title := sender
	body := mailx.Snippet(snippet, 100)
	if count > 1 {
		title = fmt.Sprintf("%s · %d new messages", sender, count)
	}
	n.c.emit("notification:new", map[string]any{"conversationId": convID, "title": title, "subtitle": subject, "body": body})
	if !n.available || n.ctx == nil {
		return
	}
	id := "conv-" + convID
	go func() {
		defer func() { _ = recover() }()
		if count > 1 {
			_ = runtime.RemoveDeliveredNotification(n.ctx, id) // collapse into one notification
		}
		if err := runtime.SendNotification(n.ctx, runtime.NotificationOptions{
			ID: id, Title: title, Subtitle: subject, Body: body,
			Data: map[string]any{"conversationId": convID, "accountId": a.ID},
		}); err != nil {
			log.Println("notify:", err)
		}
	}()
}

func (c *Core) updateBadge() {
	n := c.Store.UnreadTotal()
	label := ""
	if n > 0 {
		label = fmt.Sprint(n)
		if n > 999 {
			label = "999+"
		}
	}
	setDockBadge(label)
	c.emit("badge", n)
}

func mailParseList(s string) ([]mailx.Address, error) {
	list, err := netmail.ParseAddressList(s)
	if err != nil {
		// Accept a bare address with odd characters the RFC parser rejects.
		if strings.Contains(s, "@") && !strings.ContainsAny(s, " <>,") {
			return []mailx.Address{{Email: strings.ToLower(s)}}, nil
		}
		return nil, err
	}
	out := make([]mailx.Address, len(list))
	for i, a := range list {
		out[i] = mailx.Address{Name: a.Name, Email: strings.ToLower(a.Address)}
	}
	return out, nil
}
