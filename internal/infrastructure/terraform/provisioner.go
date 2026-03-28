package terraform

import (
	"aether/internal/domain"
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/hashicorp/hc-install/product"
	"github.com/hashicorp/hc-install/releases"
	"github.com/hashicorp/terraform-exec/tfexec"
)

type TerraformProvisioner struct {
	workingDir string
	execPath   string
}

func NewTerraformProvisioner(workingDir string) (*TerraformProvisioner, error) {
	installer := &releases.LatestVersion{
		Product: product.Terraform,
	}

	execPath, err := installer.Install(context.Background())
	if err != nil {
		return nil, err
	}

	return &TerraformProvisioner{
		workingDir: workingDir,
		execPath:   execPath,
	}, nil
}

func (p *TerraformProvisioner) Provision(ctx context.Context, job *domain.InfrastructureJob, logFunc func(string)) error {
	jobDir := filepath.Join(p.workingDir, job.ID)
	if err := os.MkdirAll(jobDir, 0755); err != nil {
		return err
	}

	// Copy template files to jobDir
	templatePath := filepath.Join(p.workingDir, "main.tf")
	content, err := os.ReadFile(templatePath)
	if err != nil {
		return fmt.Errorf("failed to read template: %w", err)
	}

	destPath := filepath.Join(jobDir, "main.tf")
	if err := os.WriteFile(destPath, content, 0644); err != nil {
		return fmt.Errorf("failed to write template to job dir: %w", err)
	}

	tf, err := tfexec.NewTerraform(jobDir, p.execPath)
	if err != nil {
		return err
	}

	// Capture output in real-time
	logger := &logWriter{logFunc: logFunc}
	tf.SetStdout(logger)
	tf.SetStderr(logger)

	logFunc("Initializing Terraform...")
	if err := tf.Init(ctx, tfexec.Upgrade(true)); err != nil {
		return fmt.Errorf("error during terraform init: %w", err)
	}

	vars := []tfexec.ApplyOption{
		tfexec.Var(fmt.Sprintf("instance_type=%s", job.InstanceSize)),
		tfexec.Var(fmt.Sprintf("region=%s", job.Region)),
		tfexec.Var(fmt.Sprintf("project_name=%s", job.ProjectName)),
	}

	logFunc("Applying Terraform changes...")
	if err := tf.Apply(ctx, vars...); err != nil {
		return fmt.Errorf("error during terraform apply: %w", err)
	}

	logFunc("Provisioning completed successfully.")
	return nil
}

type logWriter struct {
	logFunc func(string)
}

func (w *logWriter) Write(p []byte) (n int, err error) {
	w.logFunc(string(p))
	return len(p), nil
}
