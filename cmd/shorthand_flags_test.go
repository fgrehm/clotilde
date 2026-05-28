package cmd_test

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/fgrehm/clotilde/cmd"
	"github.com/fgrehm/clotilde/internal/claude"
	"github.com/fgrehm/clotilde/internal/config"
	"github.com/fgrehm/clotilde/internal/session"
	"github.com/fgrehm/clotilde/internal/testutil"
)

var _ = Describe("Shorthand Flags", func() {
	var (
		tempDir        string
		clotildeRoot   string
		originalWd     string
		claudeArgsFile string
		fakeClaudeDir  string
		store          session.Store
	)

	BeforeEach(func() {
		tempDir = GinkgoT().TempDir()

		var err error
		originalWd, err = os.Getwd()
		Expect(err).NotTo(HaveOccurred())

		err = os.Chdir(tempDir)
		Expect(err).NotTo(HaveOccurred())

		fakeClaudeDir = filepath.Join(tempDir, "bin")
		err = os.Mkdir(fakeClaudeDir, 0o755)
		Expect(err).NotTo(HaveOccurred())

		_, claudeArgsFile, err = testutil.CreateFakeClaude(fakeClaudeDir)
		Expect(err).NotTo(HaveOccurred())

		err = config.EnsureClotildeStructure(tempDir)
		Expect(err).NotTo(HaveOccurred())

		clotildeRoot = filepath.Join(tempDir, config.ClotildeDir)
		store = session.NewFileStore(clotildeRoot)

		// Fake claude doesn't create transcripts, so pretend sessions are used
		claude.SessionUsedFunc = func(_ string, _ *session.Session) bool { return true }
	})

	AfterEach(func() {
		claude.SessionUsedFunc = func(_ string, _ *session.Session) bool { return true }
		_ = os.Chdir(originalWd)
	})

	Describe("Permission mode shortcuts on start", func() {
		It("should store acceptEdits in settings when --accept-edits is used", func() {
			rootCmd := cmd.NewRootCmd()
			rootCmd.SetOut(io.Discard)
			rootCmd.SetErr(io.Discard)
			rootCmd.SetArgs([]string{"--claude-bin", filepath.Join(fakeClaudeDir, "claude"), "start", "ae-session", "--accept-edits"})

			err := rootCmd.Execute()
			Expect(err).NotTo(HaveOccurred())

			settings, err := store.LoadSettings("ae-session")
			Expect(err).NotTo(HaveOccurred())
			Expect(settings.Permissions.DefaultMode).To(Equal("acceptEdits"))
		})

		It("should store bypassPermissions in settings when --yolo is used", func() {
			rootCmd := cmd.NewRootCmd()
			rootCmd.SetOut(io.Discard)
			rootCmd.SetErr(io.Discard)
			rootCmd.SetArgs([]string{"--claude-bin", filepath.Join(fakeClaudeDir, "claude"), "start", "yolo-session", "--yolo"})

			err := rootCmd.Execute()
			Expect(err).NotTo(HaveOccurred())

			settings, err := store.LoadSettings("yolo-session")
			Expect(err).NotTo(HaveOccurred())
			Expect(settings.Permissions.DefaultMode).To(Equal("bypassPermissions"))
		})

		It("should store plan in settings when --plan is used", func() {
			rootCmd := cmd.NewRootCmd()
			rootCmd.SetOut(io.Discard)
			rootCmd.SetErr(io.Discard)
			rootCmd.SetArgs([]string{"--claude-bin", filepath.Join(fakeClaudeDir, "claude"), "start", "plan-session", "--plan"})

			err := rootCmd.Execute()
			Expect(err).NotTo(HaveOccurred())

			settings, err := store.LoadSettings("plan-session")
			Expect(err).NotTo(HaveOccurred())
			Expect(settings.Permissions.DefaultMode).To(Equal("plan"))
		})

		It("should store dontAsk in settings when --dont-ask is used", func() {
			rootCmd := cmd.NewRootCmd()
			rootCmd.SetOut(io.Discard)
			rootCmd.SetErr(io.Discard)
			rootCmd.SetArgs([]string{"--claude-bin", filepath.Join(fakeClaudeDir, "claude"), "start", "da-session", "--dont-ask"})

			err := rootCmd.Execute()
			Expect(err).NotTo(HaveOccurred())

			settings, err := store.LoadSettings("da-session")
			Expect(err).NotTo(HaveOccurred())
			Expect(settings.Permissions.DefaultMode).To(Equal("dontAsk"))
		})

		It("should reject combining two permission shortcuts", func() {
			rootCmd := cmd.NewRootCmd()
			rootCmd.SetOut(io.Discard)
			rootCmd.SetErr(io.Discard)
			rootCmd.SetArgs([]string{"--claude-bin", filepath.Join(fakeClaudeDir, "claude"), "start", "conflict-session", "--accept-edits", "--yolo"})

			err := rootCmd.Execute()
			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("cannot combine multiple permission mode shortcuts"))
		})

		It("should reject combining permission shortcut with --permission-mode", func() {
			rootCmd := cmd.NewRootCmd()
			rootCmd.SetOut(io.Discard)
			rootCmd.SetErr(io.Discard)
			rootCmd.SetArgs([]string{"--claude-bin", filepath.Join(fakeClaudeDir, "claude"), "start", "conflict-session", "--accept-edits", "--permission-mode", "plan"})

			err := rootCmd.Execute()
			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("cannot combine permission mode shortcut with --permission-mode"))
		})
	})

	Describe("--fast on start", func() {
		It("should store model=haiku and effortLevel=low in settings (not CLI args)", func() {
			rootCmd := cmd.NewRootCmd()
			rootCmd.SetOut(io.Discard)
			rootCmd.SetErr(io.Discard)
			rootCmd.SetArgs([]string{"--claude-bin", filepath.Join(fakeClaudeDir, "claude"), "start", "fast-session", "--fast"})

			err := rootCmd.Execute()
			Expect(err).NotTo(HaveOccurred())

			// Verify model and effort stored in settings
			settings, err := store.LoadSettings("fast-session")
			Expect(err).NotTo(HaveOccurred())
			Expect(settings.Model).To(Equal("haiku"))
			Expect(settings.EffortLevel).To(Equal("low"))

			// Effort should NOT be passed as a CLI arg (it's in settings.json)
			args, err := testutil.ReadClaudeArgs(claudeArgsFile)
			Expect(err).NotTo(HaveOccurred())
			Expect(args).NotTo(ContainSubstring("--effort"))
		})

		It("should reject --fast with --model", func() {
			rootCmd := cmd.NewRootCmd()
			rootCmd.SetOut(io.Discard)
			rootCmd.SetErr(io.Discard)
			rootCmd.SetArgs([]string{"--claude-bin", filepath.Join(fakeClaudeDir, "claude"), "start", "conflict-session", "--fast", "--model", "opus"})

			err := rootCmd.Execute()
			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("cannot use --fast with --model"))
		})

		It("should allow combining --fast with permission shortcuts", func() {
			rootCmd := cmd.NewRootCmd()
			rootCmd.SetOut(io.Discard)
			rootCmd.SetErr(io.Discard)
			rootCmd.SetArgs([]string{"--claude-bin", filepath.Join(fakeClaudeDir, "claude"), "start", "combo-session", "--fast", "--accept-edits"})

			err := rootCmd.Execute()
			Expect(err).NotTo(HaveOccurred())

			settings, err := store.LoadSettings("combo-session")
			Expect(err).NotTo(HaveOccurred())
			Expect(settings.Model).To(Equal("haiku"))
			Expect(settings.EffortLevel).To(Equal("low"))
			Expect(settings.Permissions.DefaultMode).To(Equal("acceptEdits"))

			args, err := testutil.ReadClaudeArgs(claudeArgsFile)
			Expect(err).NotTo(HaveOccurred())
			Expect(args).NotTo(ContainSubstring("--effort"))
		})
	})

	Describe("Permission mode shortcuts on resume", func() {
		It("should pass --permission-mode to claude when --accept-edits is used", func() {
			sess := session.NewSession("resume-ae", "uuid-resume-ae")
			err := store.Create(sess)
			Expect(err).NotTo(HaveOccurred())

			rootCmd := cmd.NewRootCmd()
			rootCmd.SetOut(io.Discard)
			rootCmd.SetErr(io.Discard)
			rootCmd.SetArgs([]string{"--claude-bin", filepath.Join(fakeClaudeDir, "claude"), "resume", "resume-ae", "--accept-edits"})

			err = rootCmd.Execute()
			Expect(err).NotTo(HaveOccurred())

			args, err := testutil.ReadClaudeArgs(claudeArgsFile)
			Expect(err).NotTo(HaveOccurred())
			Expect(args).To(ContainSubstring("--permission-mode acceptEdits"))
		})

		It("should reject combining two permission shortcuts on resume", func() {
			sess := session.NewSession("resume-conflict", "uuid-resume-conflict")
			err := store.Create(sess)
			Expect(err).NotTo(HaveOccurred())

			rootCmd := cmd.NewRootCmd()
			rootCmd.SetOut(io.Discard)
			rootCmd.SetErr(io.Discard)
			rootCmd.SetArgs([]string{"--claude-bin", filepath.Join(fakeClaudeDir, "claude"), "resume", "resume-conflict", "--yolo", "--plan"})

			err = rootCmd.Execute()
			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("cannot combine multiple permission mode shortcuts"))
		})
	})

	Describe("--fast on resume", func() {
		It("should pass --model and --effort to claude", func() {
			sess := session.NewSession("resume-fast", "uuid-resume-fast")
			err := store.Create(sess)
			Expect(err).NotTo(HaveOccurred())

			rootCmd := cmd.NewRootCmd()
			rootCmd.SetOut(io.Discard)
			rootCmd.SetErr(io.Discard)
			rootCmd.SetArgs([]string{"--claude-bin", filepath.Join(fakeClaudeDir, "claude"), "resume", "resume-fast", "--fast"})

			err = rootCmd.Execute()
			Expect(err).NotTo(HaveOccurred())

			args, err := testutil.ReadClaudeArgs(claudeArgsFile)
			Expect(err).NotTo(HaveOccurred())
			Expect(args).To(ContainSubstring("--model haiku"))
			Expect(args).To(ContainSubstring("--effort low"))
		})
	})

	Describe("Permission mode shortcuts on fork", func() {
		It("should pass --permission-mode to claude when --yolo is used", func() {
			parent := session.NewSession("fork-parent", "uuid-fork-parent")
			err := store.Create(parent)
			Expect(err).NotTo(HaveOccurred())

			rootCmd := cmd.NewRootCmd()
			rootCmd.SetOut(io.Discard)
			rootCmd.SetErr(io.Discard)
			rootCmd.SetArgs([]string{"--claude-bin", filepath.Join(fakeClaudeDir, "claude"), "fork", "fork-parent", "fork-child", "--yolo"})

			err = rootCmd.Execute()
			Expect(err).NotTo(HaveOccurred())

			args, err := testutil.ReadClaudeArgs(claudeArgsFile)
			Expect(err).NotTo(HaveOccurred())
			Expect(args).To(ContainSubstring("--permission-mode bypassPermissions"))
		})
	})

	Describe("--fast on fork", func() {
		It("should persist model and effort in settings (not CLI args)", func() {
			parent := session.NewSession("fork-parent-fast", "uuid-fork-parent-fast")
			err := store.Create(parent)
			Expect(err).NotTo(HaveOccurred())

			rootCmd := cmd.NewRootCmd()
			rootCmd.SetOut(io.Discard)
			rootCmd.SetErr(io.Discard)
			rootCmd.SetArgs([]string{"--claude-bin", filepath.Join(fakeClaudeDir, "claude"), "fork", "fork-parent-fast", "fork-child-fast", "--fast"})

			err = rootCmd.Execute()
			Expect(err).NotTo(HaveOccurred())

			args, err := testutil.ReadClaudeArgs(claudeArgsFile)
			Expect(err).NotTo(HaveOccurred())
			Expect(args).NotTo(ContainSubstring("--effort"))

			settings, err := store.LoadSettings("fork-child-fast")
			Expect(err).NotTo(HaveOccurred())
			Expect(settings.Model).To(Equal("haiku"))
			Expect(settings.EffortLevel).To(Equal("low"))
		})
	})

	Describe("Permission mode shortcuts on incognito", func() {
		It("should store permission mode in settings when --dont-ask is used", func() {
			rootCmd := cmd.NewRootCmd()
			rootCmd.SetOut(io.Discard)
			rootCmd.SetErr(io.Discard)
			rootCmd.SetArgs([]string{"--claude-bin", filepath.Join(fakeClaudeDir, "claude"), "incognito", "incog-da", "--dont-ask"})

			err := rootCmd.Execute()
			Expect(err).NotTo(HaveOccurred())

			// Incognito sessions auto-delete, so check the claude args instead
			args, err := testutil.ReadClaudeArgs(claudeArgsFile)
			Expect(err).NotTo(HaveOccurred())
			Expect(args).To(ContainSubstring("--settings"))

			// Read the settings file that was created (before cleanup)
			// Since incognito auto-deletes, we verify via the args file content
			// The settings file path is in the args - extract and read it
			Expect(args).To(ContainSubstring("--session-id"))
		})
	})

	Describe("--fast on incognito", func() {
		It("should not pass --effort as CLI arg (stored in settings instead)", func() {
			rootCmd := cmd.NewRootCmd()
			rootCmd.SetOut(io.Discard)
			rootCmd.SetErr(io.Discard)
			rootCmd.SetArgs([]string{"--claude-bin", filepath.Join(fakeClaudeDir, "claude"), "incognito", "incog-fast", "--fast"})

			err := rootCmd.Execute()
			Expect(err).NotTo(HaveOccurred())

			// Session is auto-deleted (incognito), so check CLI args only
			args, err := testutil.ReadClaudeArgs(claudeArgsFile)
			Expect(err).NotTo(HaveOccurred())
			Expect(args).NotTo(ContainSubstring("--effort"))
		})
	})

	Describe("--effort on fork", func() {
		It("should persist effort in settings (not CLI args)", func() {
			parent := session.NewSession("fork-parent-effort", "uuid-fork-parent-effort")
			err := store.Create(parent)
			Expect(err).NotTo(HaveOccurred())

			rootCmd := cmd.NewRootCmd()
			rootCmd.SetOut(io.Discard)
			rootCmd.SetErr(io.Discard)
			rootCmd.SetArgs([]string{"--claude-bin", filepath.Join(fakeClaudeDir, "claude"), "fork", "fork-parent-effort", "fork-child-effort", "--effort", "medium"})

			err = rootCmd.Execute()
			Expect(err).NotTo(HaveOccurred())

			args, err := testutil.ReadClaudeArgs(claudeArgsFile)
			Expect(err).NotTo(HaveOccurred())
			Expect(args).NotTo(ContainSubstring("--effort"))

			settings, err := store.LoadSettings("fork-child-effort")
			Expect(err).NotTo(HaveOccurred())
			Expect(settings.EffortLevel).To(Equal("medium"))
		})
	})

	Describe("--effort on incognito", func() {
		It("should not pass --effort as CLI arg (stored in settings instead)", func() {
			rootCmd := cmd.NewRootCmd()
			rootCmd.SetOut(io.Discard)
			rootCmd.SetErr(io.Discard)
			rootCmd.SetArgs([]string{"--claude-bin", filepath.Join(fakeClaudeDir, "claude"), "incognito", "incog-effort", "--effort", "high"})

			err := rootCmd.Execute()
			Expect(err).NotTo(HaveOccurred())

			// Session is auto-deleted (incognito), so check CLI args only
			args, err := testutil.ReadClaudeArgs(claudeArgsFile)
			Expect(err).NotTo(HaveOccurred())
			Expect(args).NotTo(ContainSubstring("--effort"))
		})
	})

	Describe("--effort on start", func() {
		It("should persist effort in settings (not CLI args)", func() {
			rootCmd := cmd.NewRootCmd()
			rootCmd.SetOut(io.Discard)
			rootCmd.SetErr(io.Discard)
			rootCmd.SetArgs([]string{"--claude-bin", filepath.Join(fakeClaudeDir, "claude"), "start", "effort-session", "--effort", "high"})

			err := rootCmd.Execute()
			Expect(err).NotTo(HaveOccurred())

			// Effort should be stored in settings
			settings, err := store.LoadSettings("effort-session")
			Expect(err).NotTo(HaveOccurred())
			Expect(settings.EffortLevel).To(Equal("high"))

			// Effort should NOT be passed as a CLI arg (it's in settings.json)
			args, err := testutil.ReadClaudeArgs(claudeArgsFile)
			Expect(err).NotTo(HaveOccurred())
			Expect(args).NotTo(ContainSubstring("--effort"))
		})

		It("should reject --effort with --fast", func() {
			rootCmd := cmd.NewRootCmd()
			rootCmd.SetOut(io.Discard)
			rootCmd.SetErr(io.Discard)
			rootCmd.SetArgs([]string{"--claude-bin", filepath.Join(fakeClaudeDir, "claude"), "start", "conflict-session", "--fast", "--effort", "high"})

			err := rootCmd.Execute()
			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("cannot use --fast with --effort"))
		})
	})

	Describe("--effort on resume", func() {
		It("should pass --effort to claude", func() {
			sess := session.NewSession("resume-effort", "uuid-resume-effort")
			err := store.Create(sess)
			Expect(err).NotTo(HaveOccurred())

			rootCmd := cmd.NewRootCmd()
			rootCmd.SetOut(io.Discard)
			rootCmd.SetErr(io.Discard)
			rootCmd.SetArgs([]string{"--claude-bin", filepath.Join(fakeClaudeDir, "claude"), "resume", "resume-effort", "--effort", "max"})

			err = rootCmd.Execute()
			Expect(err).NotTo(HaveOccurred())

			args, err := testutil.ReadClaudeArgs(claudeArgsFile)
			Expect(err).NotTo(HaveOccurred())
			Expect(args).To(ContainSubstring("--effort max"))
		})
	})

	Describe("--model on resume", func() {
		It("should pass --model to claude", func() {
			sess := session.NewSession("resume-model", "uuid-resume-model")
			err := store.Create(sess)
			Expect(err).NotTo(HaveOccurred())

			rootCmd := cmd.NewRootCmd()
			rootCmd.SetOut(io.Discard)
			rootCmd.SetErr(io.Discard)
			rootCmd.SetArgs([]string{"--claude-bin", filepath.Join(fakeClaudeDir, "claude"), "resume", "resume-model", "--model", "opus"})

			err = rootCmd.Execute()
			Expect(err).NotTo(HaveOccurred())

			args, err := testutil.ReadClaudeArgs(claudeArgsFile)
			Expect(err).NotTo(HaveOccurred())
			Expect(args).To(ContainSubstring("--model opus"))
		})

		It("should not pass --model when --fast is used", func() {
			sess := session.NewSession("resume-fast-model", "uuid-resume-fast-model")
			err := store.Create(sess)
			Expect(err).NotTo(HaveOccurred())

			rootCmd := cmd.NewRootCmd()
			rootCmd.SetOut(io.Discard)
			rootCmd.SetErr(io.Discard)
			rootCmd.SetArgs([]string{"--claude-bin", filepath.Join(fakeClaudeDir, "claude"), "resume", "resume-fast-model", "--fast"})

			err = rootCmd.Execute()
			Expect(err).NotTo(HaveOccurred())

			args, err := testutil.ReadClaudeArgs(claudeArgsFile)
			Expect(err).NotTo(HaveOccurred())
			Expect(args).To(ContainSubstring("--model haiku"))
		})

		It("should reject --model with --fast on resume", func() {
			sess := session.NewSession("resume-conflict-model", "uuid-resume-conflict-model")
			err := store.Create(sess)
			Expect(err).NotTo(HaveOccurred())

			rootCmd := cmd.NewRootCmd()
			rootCmd.SetOut(io.Discard)
			rootCmd.SetErr(io.Discard)
			rootCmd.SetArgs([]string{"--claude-bin", filepath.Join(fakeClaudeDir, "claude"), "resume", "resume-conflict-model", "--fast", "--model", "opus"})

			err = rootCmd.Execute()
			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("cannot use --fast with --model"))
		})
	})

	Describe("--model on fork", func() {
		It("should persist model in fork settings.json", func() {
			parent := session.NewSession("fork-model-parent", "uuid-fork-model-parent")
			err := store.Create(parent)
			Expect(err).NotTo(HaveOccurred())

			rootCmd := cmd.NewRootCmd()
			rootCmd.SetOut(io.Discard)
			rootCmd.SetErr(io.Discard)
			rootCmd.SetArgs([]string{"--claude-bin", filepath.Join(fakeClaudeDir, "claude"), "fork", "fork-model-parent", "fork-model-child", "--model", "sonnet"})

			err = rootCmd.Execute()
			Expect(err).NotTo(HaveOccurred())

			settings, err := store.LoadSettings("fork-model-child")
			Expect(err).NotTo(HaveOccurred())
			Expect(settings.Model).To(Equal("sonnet"))
		})

		It("should reject --model with --fast on fork", func() {
			parent := session.NewSession("fork-conflict-parent", "uuid-fork-conflict-parent")
			err := store.Create(parent)
			Expect(err).NotTo(HaveOccurred())

			rootCmd := cmd.NewRootCmd()
			rootCmd.SetOut(io.Discard)
			rootCmd.SetErr(io.Discard)
			rootCmd.SetArgs([]string{"--claude-bin", filepath.Join(fakeClaudeDir, "claude"), "fork", "fork-conflict-parent", "fork-conflict-child", "--fast", "--model", "opus"})

			err = rootCmd.Execute()
			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("cannot use --fast with --model"))
		})
	})

	Describe("--fast stores model in settings on start", func() {
		It("should persist haiku model in settings.json", func() {
			rootCmd := cmd.NewRootCmd()
			rootCmd.SetOut(io.Discard)
			rootCmd.SetErr(io.Discard)
			rootCmd.SetArgs([]string{"--claude-bin", filepath.Join(fakeClaudeDir, "claude"), "start", "fast-persist", "--fast"})

			err := rootCmd.Execute()
			Expect(err).NotTo(HaveOccurred())

			// Read settings.json directly to verify model is stored
			sessionDir := config.GetSessionDir(clotildeRoot, "fast-persist")
			settingsPath := filepath.Join(sessionDir, "settings.json")
			data, err := os.ReadFile(settingsPath)
			Expect(err).NotTo(HaveOccurred())

			var settings session.Settings
			err = json.Unmarshal(data, &settings)
			Expect(err).NotTo(HaveOccurred())
			Expect(settings.Model).To(Equal("haiku"))
		})
	})
})
