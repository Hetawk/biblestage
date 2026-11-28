package bible

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"

	"biblestage/backend/internal/publicdomain"
)

type Source interface {
	ListTranslations(context.Context, string) (json.RawMessage, error)
	GetPassage(context.Context, string, string) (json.RawMessage, error)
}

type Provider struct {
	youVersion   Source
	publicDomain Source
}

func NewProvider(youVersion, publicDomain Source) *Provider {
	return &Provider{youVersion: youVersion, publicDomain: publicDomain}
}

func (p *Provider) ListTranslations(ctx context.Context, language string) (json.RawMessage, error) {
	supplemental, err := p.publicDomain.ListTranslations(ctx, language)
	if err != nil {
		return nil, err
	}

	online, err := p.youVersion.ListTranslations(ctx, language)
	if err != nil {
		if isEnglish(language) {
			slog.Warn("YouVersion translations unavailable; returning public-domain translations", "error", err.Error())
			return supplemental, nil
		}
		return nil, err
	}

	var supplementalList []json.RawMessage
	if err := json.Unmarshal(supplemental, &supplementalList); err != nil {
		return nil, errors.New("public-domain provider returned an invalid translation list")
	}
	var onlineList []json.RawMessage
	if err := json.Unmarshal(online, &onlineList); err != nil {
		return nil, errors.New("YouVersion returned an invalid translation list")
	}
	for _, translation := range onlineList {
		if translationID(translation) != publicdomain.KJVTranslationID {
			supplementalList = append(supplementalList, translation)
		}
	}
	return json.Marshal(supplementalList)
}

func (p *Provider) GetPassage(ctx context.Context, translationID, reference string) (json.RawMessage, error) {
	if translationID == publicdomain.KJVTranslationID {
		return p.publicDomain.GetPassage(ctx, translationID, reference)
	}
	return p.youVersion.GetPassage(ctx, translationID, reference)
}

func isEnglish(language string) bool {
	language = strings.ToLower(language)
	return language == "en" || strings.HasPrefix(language, "en-")
}

func translationID(translation json.RawMessage) string {
	var item struct {
		ID json.RawMessage `json:"id"`
	}
	if err := json.Unmarshal(translation, &item); err != nil {
		return ""
	}
	var id string
	if err := json.Unmarshal(item.ID, &id); err == nil {
		return id
	}
	return string(item.ID)
}
