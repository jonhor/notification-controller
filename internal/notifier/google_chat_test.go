/*
Copyright 2020 The Flux authors

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package notifier

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	. "github.com/onsi/gomega"
)

func TestGoogleChat_Post(t *testing.T) {
	g := NewWithT(t)
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, err := io.ReadAll(r.Body)
		g.Expect(err).ToNot(HaveOccurred())
		var payload = GoogleChatPayload{}
		err = json.Unmarshal(b, &payload)
		g.Expect(err).ToNot(HaveOccurred())

		g.Expect(payload.Cards[0].Header.Title).To(Equal("gitrepository/webapp.gitops-system"))
		g.Expect(payload.Cards[0].Header.SubTitle).To(Equal("source-controller"))
		g.Expect(payload.Cards[0].Sections[0].Widgets[0].TextParagraph.Text).To(Equal("message"))
		g.Expect(payload.Cards[0].Sections[1].Widgets[0].KeyValue.TopLabel).To(Equal("test"))
		g.Expect(payload.Cards[0].Sections[1].Widgets[0].KeyValue.Content).To(Equal("metadata"))
	}))
	defer ts.Close()

	n, err := NewGoogleChat(t.Context(), &notifierOptions{URL: ts.URL})
	g.Expect(err).ToNot(HaveOccurred())
	googleChat := n.(*GoogleChat)

	err = googleChat.Post(context.TODO(), testEvent())
	g.Expect(err).ToNot(HaveOccurred())
}

func TestGoogleChat_PostEmptyMetadataValues(t *testing.T) {
	tests := []struct {
		name         string
		metadata     map[string]string
		wantSections int
		wantLabels   []string
	}{
		{
			name: "empty and blank values are dropped",
			metadata: map[string]string{
				"test":  "metadata",
				"empty": "",
				"blank": "  ",
			},
			wantSections: 2,
			wantLabels:   []string{"test"},
		},
		{
			name: "metadata section is omitted when all values are empty",
			metadata: map[string]string{
				"empty": "",
				"blank": " \n",
			},
			wantSections: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := NewWithT(t)

			var payload GoogleChatPayload
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				b, err := io.ReadAll(r.Body)
				g.Expect(err).ToNot(HaveOccurred())
				g.Expect(json.Unmarshal(b, &payload)).To(Succeed())
			}))
			defer ts.Close()

			n, err := NewGoogleChat(t.Context(), &notifierOptions{URL: ts.URL})
			g.Expect(err).ToNot(HaveOccurred())

			event := testEvent()
			event.Metadata = tt.metadata
			g.Expect(n.Post(t.Context(), event)).To(Succeed())

			g.Expect(payload.Cards).To(HaveLen(1))
			sections := payload.Cards[0].Sections
			g.Expect(sections).To(HaveLen(tt.wantSections))
			for _, s := range sections {
				g.Expect(s.Widgets).ToNot(BeEmpty())
			}

			if len(tt.wantLabels) > 0 {
				var labels []string
				for _, w := range sections[1].Widgets {
					g.Expect(w.KeyValue).ToNot(BeNil())
					g.Expect(w.KeyValue.Content).ToNot(BeEmpty())
					labels = append(labels, w.KeyValue.TopLabel)
				}
				g.Expect(labels).To(Equal(tt.wantLabels))
			}
		})
	}
}
