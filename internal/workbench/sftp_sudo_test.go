package workbench

import (
	"sync/atomic"
	"testing"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/headless"
	"motty/internal/sftpclient"
)

type sudoSFTPTestConn struct {
	*fakeConn
	remote *workbenchSFTPRemote
	opens  atomic.Int32
}

func (conn *sudoSFTPTestConn) OpenSudoSFTP(string) (sftpclient.Remote, error) {
	conn.opens.Add(1)
	return conn.remote, nil
}

func TestSFTPModeControlInFilesPanel(t *testing.T) {
	state, session, fake, remote := openTestSFTP(t)
	privileged := &sudoSFTPTestConn{fakeConn: fake, remote: remote}
	session.conn = privileged
	var canvas gfx.Canvas
	preview, err := headless.Open(app.Config{
		Title: "Files panel", Width: 1400, Height: 900, Tree: Tree(),
		Paint: state.Paint, OnPointer: state.Pointer, OnResize: state.Resize,
	}, &canvas, headless.Options{Scale: 1})
	if err != nil {
		t.Fatal(err)
	}
	defer preview.Close()
	mode, ok := hitByID(&canvas, hitSFTPPanelSudoMode)
	if !ok || mode.Checked || mode.Label != state.messages.SFTPModeToggle || mode.Bounds.Y >= state.contextRect.Y+infoBarHeight {
		t.Fatalf("expected an unchecked sudo toggle in the panel title, got %+v", mode)
	}
	if err := preview.Click(mode.Bounds.X+mode.Bounds.Width/2, mode.Bounds.Y+mode.Bounds.Height/2); err != nil {
		t.Fatal(err)
	}
	if privileged.opens.Load() != 0 || state.modal != modalSudoSFTP || session.files.sudo {
		t.Fatal("the panel toggle must ask before changing remote file privileges")
	}
	state.Click(hitSudoSFTPCancel)
	state.Click(hitSFTPPanelSudoMode)
	state.sudoSFTP.password.Insert("secret")
	state.Click(hitSudoSFTPEnable)
	waitSFTP(t, state, session, func(v *sftpView) bool { return v.sudo && !v.busy })
	canvas.Reset()
	state.Paint(&canvas, gfx.Size{Width: 1400, Height: 900})
	if mode, ok := hitByID(&canvas, hitSFTPPanelSudoMode); !ok || !mode.Checked {
		t.Fatal("the panel toggle did not reflect the authorized mode")
	}
	state.Click(hitSFTPPanelSudoMode)
	waitSFTP(t, state, session, func(v *sftpView) bool { return !v.sudo && !v.busy })
	state.Click(hitSFTPPaneToggle)
	canvas.Reset()
	state.Paint(&canvas, gfx.Size{Width: 1400, Height: 900})
	if _, ok := hitByID(&canvas, hitSFTPPanelSudoMode); ok {
		t.Fatal("the local panel offers remote file privileges")
	}

	state.Click(hitSFTPPaneToggle)
	session.host.Transfer = transferSCP
	canvas.Reset()
	state.Paint(&canvas, gfx.Size{Width: 1400, Height: 900})
	if _, ok := hitByID(&canvas, hitSFTPPanelSudoMode); ok {
		t.Fatal("the SCP-only panel offered an SFTP sudo toggle")
	}
}
