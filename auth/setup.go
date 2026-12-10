package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
)

// setup writes the kubeconfig (newKubeconfig) with mode 0600. One that exists already is kept as it
// is: the settings do not change during a pod's life, and the user may have changed it.
func (e *env) setup(w io.Writer) error {
	s, err := loadSettings(e.settingsFile)
	if err != nil {
		return err
	}
	if _, err := os.Stat(e.kubeconfig); err == nil {
		fmt.Fprintln(w, "kept the existing", e.kubeconfig)
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	var ca []byte
	if s.hasCluster() {
		if ca, err = s.clusterCA(); err != nil {
			return err
		}
	}
	k := newKubeconfig(s, ca, e.self, e.state.tokenFile())
	data, err := json.MarshalIndent(k, "", "  ")
	if err != nil {
		return err
	}
	if err := writeFile(e.kubeconfig, append(data, '\n'), 0o600); err != nil {
		return err
	}
	if len(k.Contexts) == 1 {
		fmt.Fprintf(w, "wrote %s: context %s (current)\n", e.kubeconfig, k.Contexts[0].Name)
	} else {
		fmt.Fprintf(w, "wrote %s: contexts %s (current) and %s\n", e.kubeconfig, k.Contexts[0].Name, k.Contexts[1].Name)
	}
	return nil
}
