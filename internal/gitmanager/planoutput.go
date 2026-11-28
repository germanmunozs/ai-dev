package gitmanager

import "errors"

// PlanOutputRequest names where a plan is exported and what it must avoid.
type PlanOutputRequest struct {
	Path              string
	WorkingDir        string
	Inspection        GitInspection
	ObserveFilesystem func(path string) (FilesystemObservation, error)
}

// prohibitedAreas are the physical areas a plan may never be written into
// (F008-FR-182): the project root, its Git and common directories, and the
// inspected linked worktrees with their Git directories.
func prohibitedAreas(inspection GitInspection) []string {
	areas := []string{string(inspection.ProjectIdentity.ReversiblePathBytes())}
	observation := inspection.Observation
	for _, path := range []ObservedPath{observation.GitDir, observation.CommonDir} {
		if !path.IsZero() {
			areas = append(areas, string(path.Bytes()))
		}
	}
	for _, worktree := range observation.LinkedWorktrees() {
		areas = append(areas, string(worktree.WorktreePath.Bytes()))
		if !worktree.GitDirPath.IsZero() {
			areas = append(areas, string(worktree.GitDirPath.Bytes()))
		}
	}
	return areas
}

// ProductionParentCheck is the plan-output parent check of F008-FR-182: the
// directory's filesystem must be observable and a supported production
// filesystem.
func ProductionParentCheck(observe func(path string) (FilesystemObservation, error)) func(string) error {
	if observe == nil {
		return nil
	}
	return func(parent string) error {
		observation, err := observe(parent)
		if err != nil {
			return errors.New("the output filesystem cannot be observed")
		}
		profile, err := ClassifyFilesystem(FilesystemRolePlanOutputParent, observation, CertifiedPrimitives(observation))
		if err != nil || RequireProductionFilesystem(profile) != nil {
			return errors.New("the output directory is not on a supported production filesystem")
		}
		return nil
	}
}
