/****************************************************************************
 *
 * Copyright (c) 2024 plgd.dev s.r.o.
 *
 * Licensed under the Apache License, Version 2.0 (the "License"),
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *      http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing,
 * software distributed under the License is distributed on an
 * "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND,
 * either express or implied. See the License for the specific
 * language governing permissions and limitations under the License.
 *
 ****************************************************************************/

package cloud

import (
	"context"
	"errors"
	"fmt"
	"hash/crc32"
	"strconv"
	"strings"

	"github.com/plgd-dev/device/v2/bridge/resources"
	ocfCloud "github.com/plgd-dev/device/v2/pkg/ocf/cloud"
	"github.com/plgd-dev/device/v2/schema"
	"github.com/plgd-dev/go-coap/v3/message/codes"
	"github.com/plgd-dev/go-coap/v3/tcp/client"
)

var (
	ErrCannotPublishResources   = errors.New("cannot publish resources")
	ErrCannotUnpublishResources = errors.New("cannot unpublish resources")
)

func errCannotPublishResources(err error) error {
	return fmt.Errorf("%w: %w", ErrCannotPublishResources, err)
}

func errCannotUnpublishResources(err error) error {
	return fmt.Errorf("%w: %w", ErrCannotUnpublishResources, err)
}

func (c *Manager) getLinksToPublish(readyResources map[string]struct{}) schema.ResourceLinks {
	if c.resourcesPublished && len(readyResources) == 0 {
		return nil
	}
	links := c.getLinks(schema.Endpoints{}, c.deviceID, nil, resources.PublishToCloud)
	patchDeviceLink(links)
	if !c.resourcesPublished {
		return links
	}
	filtered := make(schema.ResourceLinks, 0, len(readyResources))
	for _, l := range links {
		if _, ok := readyResources[l.Href]; ok {
			filtered = append(filtered, l)
		}
	}
	return filtered
}

func (c *Manager) publishResources(ctx context.Context) error {
	readyResources := c.popReadyToPublishResources()
	links := c.getLinksToPublish(readyResources)
	if len(links) == 0 {
		return nil
	}
	wkRd := ocfCloud.PublishResourcesRequest{
		DeviceID:   c.deviceID.String(),
		Links:      links,
		TimeToLive: 0,
	}
	client := c.getClient()
	if client == nil {
		return errCannotPublishResources(errors.New("no connection"))
	}
	req, err := newPostRequest(ctx, client, ocfCloud.ResourceDirectory, wkRd)
	if err != nil {
		return errCannotPublishResources(err)
	}
	resp, err := client.Do(req)
	if err != nil {
		return errCannotPublishResources(err)
	}
	if resp.Code() != codes.Changed {
		return errCannotPublishResources(fmt.Errorf("unexpected status code %v", resp.Code()))
	}
	c.resourcesPublished = true
	c.logger.Infof("resources published")
	return nil
}

func getInstanceID(href string) int64 {
	h := crc32.New(crc32.IEEETable)
	_, _ = h.Write([]byte(href))
	return int64(h.Sum32())
}

func toQuery(deviceID string, hrefs []string) string {
	var buf strings.Builder
	buf.WriteString("di=")
	buf.WriteString(deviceID)
	for _, href := range hrefs {
		buf.WriteString("&ins=")
		buf.WriteString(strconv.FormatInt(getInstanceID(href), 10))
	}
	return buf.String()
}

func (c *Manager) unpublishResources(ctx context.Context) error {
	firstRun := true
	for {
		// take only 10 resources to unpublish in one step because of the query length limit(255 characters)
		readyResouces := c.popReadyToUnpublishResources(10)
		if len(readyResouces) == 0 {
			if firstRun {
				// to not produce log
				return nil
			}
			break
		}
		conn := c.getClient()
		if conn == nil {
			return errCannotUnpublishResources(errors.New("no connection"))
		}
		firstRun = false
		if err := c.unpublishResourcesBatch(ctx, conn, readyResouces); err != nil {
			return errCannotUnpublishResources(err)
		}
	}
	c.logger.Infof("resources unpublished")
	return nil
}

func (c *Manager) unpublishResourcesBatch(ctx context.Context, conn *client.Conn, hrefs []string) error {
	req, err := newDeleteRequest(ctx, conn, ocfCloud.ResourceDirectory)
	if err != nil {
		return err
	}
	if err = req.AddQuery(toQuery(c.deviceID.String(), hrefs)); err != nil {
		return err
	}
	resp, err := conn.Do(req)
	if err != nil {
		return err
	}
	if resp.Code() != codes.Deleted {
		return fmt.Errorf("unexpected status code %v", resp.Code())
	}
	return nil
}
