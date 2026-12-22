package manifest

import (
	"log/slog"

	"github.com/google/go-jsonnet"
	"github.com/kartverket/skipctl/pkg/constants"
	"github.com/kartverket/skipctl/pkg/logging"
	"github.com/yannh/kubeconform/pkg/validator"
)

type Validator struct {
	k8s        *K8sValidator
	kustomize  *KustomizeRenderer // output is discarded, only Build is used
	res        *ValidateResult
	outputJSON bool
}

func NewValidator(tempDir string, outputJSON bool) *Validator {
	return &Validator{
		k8s:        NewK8sValidator(tempDir),
		kustomize:  NewKustomizeRenderer(slog.New(slog.DiscardHandler), false),
		res:        &ValidateResult{},
		outputJSON: outputJSON,
	}
}

func (v *Validator) ValidateManifest(file *Document) error {
	switch file.Extension {
	case constants.ManifestSuffixJsonnet:
		if jerr := v.validateJsonnet(file); jerr != nil {
			return jerr
		}
		return nil
	case constants.ManifestSuffixYaml, constants.ManifestSuffixYml:
		if yerr := v.validateYaml(file); yerr != nil {
			return yerr
		}
		return nil
	case constants.ManifestKustomizeYaml, constants.ManifestKustomizeYml:
		if kerr := v.validateKustomize(file); kerr != nil {
			return kerr
		}
		return nil
	}
	return nil
}

func (v *Validator) validateJsonnet(file *Document) error {
	// There is a memory corruption bug that leads to segfaults if we reuse the same VM for multiple evaluations.
	// if there is a syntax error within the Jsonnet file, the VM gets corrupted and cannot be used again.
	vm := jsonnet.MakeVM()

	node, err := jsonnet.SnippetToAST(file.Name, file.Content)
	if err != nil {
		v.res.ErrorCount++
		logging.LogValidationErrors(file.Name, nil, err, v.outputJSON)
		return err
	}

	content, err := vm.Evaluate(node)
	if err != nil {
		v.res.ErrorCount++
		logging.LogValidationErrors(file.Name, nil, err, v.outputJSON)
		return err
	}
	summary, k8err := v.k8s.validateK8sSchema(file.Name, content)

	// Log validation errors for each result
	for _, result := range summary.Result {
		if result.Status == validator.Invalid || result.Status == validator.Error {
			logging.LogValidationErrors(file.Name, result.ValidationErrors, result.Err, v.outputJSON)
		}
	}

	v.countValidateRes(&summary)
	return k8err
}

func (v *Validator) validateYaml(d *Document) error {
	summary, jerr := v.k8s.validateK8sSchema(d.Name, d.Content)

	// Log validation errors for each result
	for _, result := range summary.Result {
		if result.Status == validator.Invalid || result.Status == validator.Error {
			logging.LogValidationErrors(d.Name, result.ValidationErrors, result.Err, v.outputJSON)
		}
	}

	v.countValidateRes(&summary)
	return jerr
}

func (v *Validator) validateKustomize(d *Document) error {
	content, err := v.kustomize.Build(d)
	if err != nil {
		v.res.ErrorCount++
		logging.LogValidationErrors(d.Name, nil, err, v.outputJSON)
		return err
	}

	result, results, kerr := v.k8s.validateK8sSchema(d.Name, string(content))

	// Log validation errors for each result
	for _, r := range results {
		logging.LogValidationErrors(d.Name, r.ValidationErrors, r.Err, v.outputJSON)
	}

	v.countValidateRes(&result)
	return kerr
}

func (v *Validator) countValidateRes(result *ValidateResult) {
	v.res.ErrorCount += result.ErrorCount
	v.res.InvalidCount += result.InvalidCount
	v.res.SkippedCount += result.SkippedCount
	v.res.ValidCount += result.ValidCount
}

func (v *Validator) GetResults() *ValidateResult {
	return v.res
}
