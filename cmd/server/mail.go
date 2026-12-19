package main

import (
	"bytes"
	"crypto/tls"
	"errors"
	"fmt"
	"log"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/smtp"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Retire tout ce qui pourrait injecter un en-tête dans un e-mail.
func headerSafe(s string) string {
	s = strings.NewReplacer("\r", " ", "\n", " ", "\x00", "").Replace(s)
	if len(s) > 200 {
		s = s[:200]
	}
	return s
}

func buildMessage(from, to, subject, body string) []byte {
	var b bytes.Buffer
	host := "instalyo"
	if i := strings.LastIndex(from, "@"); i >= 0 {
		host = from[i+1:]
	}
	fmt.Fprintf(&b, "From: %s\r\n", headerSafe(from))
	fmt.Fprintf(&b, "To: %s\r\n", headerSafe(to))
	fmt.Fprintf(&b, "Subject: %s\r\n", mime.QEncoding.Encode("utf-8", headerSafe(subject)))
	fmt.Fprintf(&b, "Date: %s\r\n", time.Now().Format(time.RFC1123Z))
	fmt.Fprintf(&b, "Message-ID: <%s@%s>\r\n", newID(), headerSafe(host))
	b.WriteString("MIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\nContent-Transfer-Encoding: quoted-printable\r\nAuto-Submitted: auto-generated\r\n\r\n")
	w := quotedprintable.NewWriter(&b)
	w.Write([]byte(strings.ReplaceAll(body, "\n", "\r\n")))
	w.Close()
	return b.Bytes()
}

// sendMail envoie un e-mail texte. Le chiffrement est obligatoire sauf en mode « none »
// (à réserver à un relais local). Le mot de passe n'est jamais envoyé sans TLS.
func sendMail(c SMTPConf, to, subject, body string) error {
	if c.Host == "" || c.From == "" {
		return errors.New("service e-mail non configuré")
	}
	from, ok := validEmail(c.From)
	if !ok {
		return errors.New("adresse d'expédition invalide")
	}
	rcpt, ok := validEmail(to)
	if !ok {
		return errors.New("adresse de destination invalide")
	}
	addr := net.JoinHostPort(c.Host, strconv.Itoa(c.Port))
	dialer := &net.Dialer{Timeout: 15 * time.Second}
	tlsConf := &tls.Config{ServerName: c.Host, MinVersion: tls.VersionTLS12}

	var conn net.Conn
	var err error
	if c.Security == "tls" {
		conn, err = tls.DialWithDialer(dialer, "tcp", addr, tlsConf)
	} else {
		conn, err = dialer.Dial("tcp", addr)
	}
	if err != nil {
		return fmt.Errorf("connexion impossible à %s : %w", addr, err)
	}
	conn.SetDeadline(time.Now().Add(45 * time.Second))
	cl, err := smtp.NewClient(conn, c.Host)
	if err != nil {
		conn.Close()
		return fmt.Errorf("serveur SMTP : %w", err)
	}
	defer cl.Close()
	if err := cl.Hello("localhost"); err != nil {
		return err
	}
	if c.Security == "starttls" {
		if ok, _ := cl.Extension("STARTTLS"); !ok {
			return errors.New("le serveur ne propose pas STARTTLS : choisissez « TLS » ou un autre port")
		}
		if err := cl.StartTLS(tlsConf); err != nil {
			return fmt.Errorf("STARTTLS : %w", err)
		}
	}
	if c.User != "" {
		// smtp.PlainAuth refuse d'envoyer le mot de passe sans TLS (sauf vers localhost).
		if err := cl.Auth(smtp.PlainAuth("", c.User, c.Pass, c.Host)); err != nil {
			return fmt.Errorf("identifiants refusés : %w", err)
		}
	}
	if err := cl.Mail(from); err != nil {
		return fmt.Errorf("expéditeur refusé : %w", err)
	}
	if err := cl.Rcpt(rcpt); err != nil {
		return fmt.Errorf("destinataire refusé : %w", err)
	}
	w, err := cl.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(buildMessage(from, rcpt, subject, body)); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return cl.Quit()
}

// ---------- envoi en arrière-plan avec limites anti-abus ----------

type Mailer struct {
	store *Store
	mu    sync.Mutex
	perTo map[string]time.Time // dernier e-mail automatique par destinataire
	day   string
	count int
	Last  struct {
		At  time.Time
		Err string
	}
}

const mailsPerDay = 300

func (m *Mailer) allow(to string, minGap time.Duration) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.perTo == nil {
		m.perTo = map[string]time.Time{}
	}
	if d := today(); d != m.day {
		m.day, m.count = d, 0
	}
	if m.count >= mailsPerDay {
		return false
	}
	key := strings.ToLower(to)
	if t, ok := m.perTo[key]; ok && time.Since(t) < minGap {
		return false
	}
	m.perTo[key] = time.Now()
	m.count++
	return true
}

func (m *Mailer) record(err error) {
	m.mu.Lock()
	m.Last.At = time.Now()
	if err != nil {
		m.Last.Err = err.Error()
	} else {
		m.Last.Err = ""
	}
	m.mu.Unlock()
}

func (m *Mailer) Async(to, subject, body string, minGap time.Duration) {
	if !m.allow(to, minGap) {
		log.Printf("e-mail vers %s ignoré (limite anti-abus)", to)
		return
	}
	c := m.store.Config().SMTP
	go func() {
		err := sendMail(c, to, subject, body)
		m.record(err)
		if err != nil {
			log.Printf("e-mail vers %s : %v", to, err)
		}
	}()
}

func (m *Mailer) siteURL() string {
	if u := m.store.Config().PublicURL; u != "" {
		return u
	}
	return "notre site"
}

// Dans les e-mails envoyés à des adresses saisies par le public, on n'écrit qu'un nom
// « propre » (lettres, chiffres, ponctuation simple) : impossible d'y glisser un lien publicitaire.
var reMailName = regexp.MustCompile(`[^\p{L}\p{N} .+_#()-]`)

func safeName(n string) string {
	n = reMailName.ReplaceAllString(n, "")
	n = strings.NewReplacer("http", "", "www.", "", "..", ".").Replace(n)
	if r := []rune(n); len(r) > 60 {
		n = string(r[:60])
	}
	if strings.TrimSpace(n) == "" {
		return "votre logiciel"
	}
	return strings.TrimSpace(n)
}

func (m *Mailer) NewRequest(r Request) {
	c := m.store.Config().SMTP
	if c.Host == "" {
		return
	}
	adminName := r.Name
	r.Name = safeName(r.Name)
	if c.ConfirmUser {
		m.Async(r.Email, "Demande reçue : "+r.Name,
			fmt.Sprintf("Bonjour,\n\nNous avons bien reçu votre demande d'ajout du logiciel « %s ».\nNous la vérifions et vous écrirons dès qu'elle sera traitée.\n\nVous n'êtes pas à l'origine de cette demande ? Ignorez simplement ce message.\n\nL'équipe %s\n%s",
				r.Name, m.store.Site().Theme.SiteName, m.siteURL()), 10*time.Minute)
	}
	if c.NotifyAdmin && c.AdminTo != "" {
		m.Async(c.AdminTo, "Nouvelle demande : "+r.Name,
			fmt.Sprintf("Nouvelle demande d'ajout sur %s\n\nLogiciel : %s\nSite : %s\nCatégorie : %s\nE-mail : %s\nMessage : %s\n\nGérez-la depuis Instalyo Admin.",
				m.siteURL(), adminName, r.URL, r.Cat, r.Email, r.Why), 0)
	}
}

func (m *Mailer) StatusChanged(r Request) {
	c := m.store.Config().SMTP
	if c.Host == "" || !c.NotifyDone {
		return
	}
	r.Name = safeName(r.Name)
	switch r.Status {
	case "ajoutée":
		m.Async(r.Email, r.Name+" est disponible",
			fmt.Sprintf("Bonjour,\n\nBonne nouvelle : « %s » a été ajouté au catalogue. Vous pouvez dès maintenant l'installer depuis %s.\n\nMerci pour votre suggestion !\nL'équipe %s",
				r.Name, m.siteURL(), m.store.Site().Theme.SiteName), 0)
	case "refusée":
		m.Async(r.Email, "Votre demande : "+r.Name,
			fmt.Sprintf("Bonjour,\n\nMerci pour votre suggestion. « %s » n'a pas pu être ajouté au catalogue pour le moment (logiciel indisponible dans winget et Chocolatey, ou non conforme).\n\nL'équipe %s",
				r.Name, m.store.Site().Theme.SiteName), 0)
	}
}
