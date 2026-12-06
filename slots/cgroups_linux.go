package slots

import (
	"fmt"
	"io/fs"
	"path"
	"strings"
)

func runnerCgroups(root fs.FS) ([]string, error) {
	membership, err := fs.ReadFile(root, "proc/self/cgroup")
	if err != nil {
		return nil, err
	}
	mounts, err := fs.ReadFile(root, "proc/self/mountinfo")
	if err != nil {
		return nil, err
	}
	return cgroupPaths(string(membership), string(mounts))
}

func cgroupPaths(membership, mounts string) ([]string, error) {
	for line := range strings.SplitSeq(membership, "\n") {
		group, ok := strings.CutPrefix(line, "0::")
		if !ok {
			continue
		}
		mountRoot, mount := cgroupMount(group, mounts)
		if mount == "" {
			return nil, fmt.Errorf("no cgroup v2 mount for %s", group)
		}
		dir := path.Join(mount, strings.TrimPrefix(path.Clean(group), mountRoot))
		var groups []string
		for ; dir != mount; dir = path.Dir(dir) {
			groups = append(groups, strings.TrimPrefix(dir, "/"))
		}
		return append(groups, strings.TrimPrefix(mount, "/")), nil
	}
	return nil, nil
}

func cgroupMount(group, mounts string) (string, string) {
	escapes := strings.NewReplacer(`\040`, " ", `\011`, "\t", `\012`, "\n", `\134`, "\\")
	var bestRoot, bestMount string
	for line := range strings.SplitSeq(mounts, "\n") {
		record, filesystem, ok := strings.Cut(line, " - ")
		fields := strings.Fields(record)
		if !ok || !strings.HasPrefix(filesystem, "cgroup2 ") || len(fields) < 5 {
			continue
		}
		root, mount := escapes.Replace(fields[3]), escapes.Replace(fields[4])
		if group == root || strings.HasPrefix(group, strings.TrimSuffix(root, "/")+"/") {
			if len(root) >= len(bestRoot) {
				bestRoot, bestMount = root, mount
			}
		} else if group == "/" && bestMount == "" {
			// In a private cgroup namespace the process may see the mount
			// root as "/", even though mountinfo names the host path.
			bestRoot, bestMount = "/", mount
		}
	}
	return bestRoot, bestMount
}
