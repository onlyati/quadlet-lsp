package syntax

import (
	"encoding/json"
	"log"
	"slices"
	"strconv"
	"strings"

	"github.com/onlyati/quadlet-lsp/internal/utils"
	"github.com/onlyati/quadlet-lsp/internal/workspace"
)

// The exposed port is not present in the image
var qsr011 = Rule{
	ID:    "qsr011",
	Files: []string{"container", "pod"},
	Check: func(c *Context) {
		properties := c.Unit.All(c.Section, "PublishPort")
		if len(properties) == 0 {
			return
		}

		exposed, failedImage := qsr011ExposedPorts(c)
		for _, p := range properties {
			qsr011CheckPort(c, p, exposed, failedImage)
		}
	},
}

func qsr011CheckPort(c *Context, p workspace.Property, exposed []string, failedImage string) {
	containerPort := p.Value[strings.LastIndex(p.Value, ":")+1:]
	containerPort, _, _ = strings.Cut(containerPort, "/")

	ports := []string{containerPort}
	if first, last, isRange := strings.Cut(containerPort, "-"); isRange {
		start, err := strconv.Atoi(first)
		if err != nil {
			c.Info(p, "Not able to verify exposed ports, because start port is not a number: %v", first)
			return
		}
		end, err := strconv.Atoi(last)
		if err != nil {
			c.Info(p, "Not able to verify exposed ports, because end port is not a number: %v", last)
			return
		}

		ports = nil
		for i := start; i <= end; i++ {
			ports = append(ports, strconv.Itoa(i))
		}
	}

	for _, port := range ports {
		if slices.Contains(exposed, port) {
			continue
		}
		if failedImage != "" {
			c.Info(p, "Not able to verify exposed ports, because image not pulled: [%s]", failedImage)
		} else {
			c.Error(p, "Port (%s) is not exposed in the image, exposed ports: %v", port, exposed)
		}
		return
	}
}

// qsr011ExposedPorts collects the exposed ports from the images that belong to
// the Quadlet. If one of them cannot be inspected, then its name is returned.
func qsr011ExposedPorts(c *Context) (ports []string, failedImage string) {
	containers := []*workspace.Unit{c.Unit}
	if c.Unit.Type == "pod" {
		containers = nil
		for _, reference := range c.Workspace.ReferencesTo(c.Unit.Name) {
			if reference.Unit.Type == "container" && reference.Property.Name == "Pod" {
				containers = append(containers, reference.Unit)
			}
		}
	}

	for _, container := range containers {
		image, found := qsr011Image(c.Workspace, container)
		if !found {
			continue
		}
		imagePorts, err := qsr011InspectImage(c.Commander, image)
		if err != nil {
			log.Printf("failed to inspect image: %+v", err.Error())
			return ports, image
		}
		for _, port := range imagePorts {
			if !slices.Contains(ports, port) {
				ports = append(ports, port)
			}
		}
	}
	return ports, ""
}

// qsr011Image tells the name of the image that is used by the container.
func qsr011Image(w *workspace.Workspace, container *workspace.Unit) (string, bool) {
	image, found := container.Last("Container", "Image")
	if !found || strings.HasSuffix(image.Value, ".build") {
		// Exposed ports of builds are not known
		return "", false
	}
	if strings.HasSuffix(image.Value, ".image") {
		unit, exists := w.Find(image.Value)
		if !exists {
			return "", false
		}
		image, found = unit.Last("Image", "Image")
	}
	return strings.TrimSuffix(image.Value, ":"), found
}

func qsr011InspectImage(commander utils.Commander, image string) ([]string, error) {
	output, err := commander.Run("podman", "image", "inspect", image)
	if err != nil {
		return nil, err
	}
	if len(output) == 0 {
		return nil, nil
	}

	var images []struct {
		Config struct {
			ExposedPorts map[string]any
		}
	}
	if err := json.Unmarshal([]byte(strings.Join(output, "")), &images); err != nil {
		return nil, err
	}

	var ports []string
	for _, i := range images {
		for port := range i.Config.ExposedPorts {
			port, _, _ = strings.Cut(port, "/")
			ports = append(ports, port)
		}
	}
	slices.Sort(ports)
	return ports, nil
}
