package service

import (
	"crypto/rand"
	"math/big"
	"strings"

	"github.com/tidwall/gjson"
)

type moderationExtractImageMode uint8

const (
	moderationImagesExtract   moderationExtractImageMode = iota // Extract image URLs and data URIs in full.
	moderationImagesCountOnly                                   // Detect image presence without copying base64 strings.
	moderationImagesSkip                                        // Skip image inspection completely (e.g. keyword-only).
)

func ExtractContentModerationText(protocol string, body []byte) string {
	return ExtractContentModerationInput(protocol, body).Text
}

func ExtractContentModerationInput(protocol string, body []byte) ContentModerationInput {
	return extractContentModerationInputWithMode(protocol, body, true, moderationImagesExtract)
}

// Keyword checks share semantic moderation's current-user boundaries, but must
// inspect client-supplied reminder blocks as ordinary user text.
func extractContentModerationKeywordText(protocol string, body []byte) string {
	return extractContentModerationInputWithMode(protocol, body, false, moderationImagesSkip).Text
}

type moderationTextCollector struct {
	dual            bool
	filterReminders bool
	imageMode       moderationExtractImageMode
}

type moderationExtractState struct {
	keywordParts  []string
	semanticParts []string
	images        []string
	skippedImages int
}

func extractContentModerationInputWithMode(protocol string, body []byte, filterReminders bool, imageMode moderationExtractImageMode) ContentModerationInput {
	if len(body) == 0 || !gjson.ValidBytes(body) {
		return ContentModerationInput{}
	}
	collector := moderationTextCollector{
		filterReminders: filterReminders,
		imageMode:       imageMode,
	}
	var state moderationExtractState
	collector.collectProtocol(protocol, body, &state)

	text := normalizeContentModerationText(strings.Join(state.semanticParts, "\n"))
	if filterReminders {
		text = trimRunes(text, maxModerationInputRunes)
	}
	return ContentModerationInput{
		Text:          text,
		Images:        normalizeModerationImages(state.images),
		skippedImages: state.skippedImages,
	}
}

// extractContentModerationPair validates body once and extracts both the
// unfiltered keyword text (including <system-reminder> blocks, without rune
// truncation) and the normalized semantic input in a single pass.
func extractContentModerationPair(protocol string, body []byte, imageMode moderationExtractImageMode) (string, ContentModerationInput) {
	if len(body) == 0 || !gjson.ValidBytes(body) {
		return "", ContentModerationInput{}
	}
	collector := moderationTextCollector{
		dual:            true,
		filterReminders: true,
		imageMode:       imageMode,
	}
	var state moderationExtractState
	collector.collectProtocol(protocol, body, &state)

	keywordText := normalizeContentModerationText(strings.Join(state.keywordParts, "\n"))
	semanticText := trimRunes(normalizeContentModerationText(strings.Join(state.semanticParts, "\n")), maxModerationInputRunes)
	semantic := ContentModerationInput{
		Text:          semanticText,
		Images:        normalizeModerationImages(state.images),
		skippedImages: state.skippedImages,
	}
	return keywordText, semantic
}

func (collector moderationTextCollector) collectProtocol(protocol string, body []byte, state *moderationExtractState) {
	switch protocol {
	case ContentModerationProtocolAnthropicMessages:
		collector.collectLastAnthropicUserMessage(gjson.GetBytes(body, "messages"), state)
	case ContentModerationProtocolOpenAIChat:
		collector.collectLastRoleMessage(gjson.GetBytes(body, "messages"), "user", state)
	case ContentModerationProtocolOpenAIResponses:
		collector.collectLastResponsesInput(gjson.GetBytes(body, "input"), state)
	case ContentModerationProtocolGemini:
		collector.collectLastGeminiContent(gjson.GetBytes(body, "contents"), state)
	case ContentModerationProtocolOpenAIImages:
		fields := gjson.GetManyBytes(body, "prompt", "images")
		collector.addModerationText(state, fields[0].String())
		collector.collectContentValue(fields[1], state)
	case ContentModerationProtocolTypeSafeSystemOne:
		// System One carries no client-harness reminder blocks, so a literal
		// <system-reminder> is ordinary user text and must never be skipped.
		sysCollector := moderationTextCollector{dual: collector.dual, filterReminders: false, imageMode: moderationImagesSkip}
		sysCollector.collectSystemOneInput(body, state)
	default:
		fields := gjson.GetManyBytes(body, "input", "messages", "contents")
		collector.collectLastResponsesInput(fields[0], state)
		collector.collectLastRoleMessage(fields[1], "user", state)
		collector.collectLastGeminiContent(fields[2], state)
	}
}

// collectSystemOneInput moderates every client-controlled text of a System One
// request: question IDs, every question field except the validated type,
// unknown top-level extension fields, and the evaluated state. Object keys are
// sent to Jev as part of the JSON, so they are moderated like values.
func (collector moderationTextCollector) collectSystemOneInput(body []byte, state *moderationExtractState) {
	root := gjson.ParseBytes(body)
	questions := root.Get("questions")
	if !questions.IsObject() {
		collector.collectSystemOneText(questions, state)
	}
	questions.ForEach(func(id, question gjson.Result) bool {
		collector.addUnfilteredText(state, id.String())
		if !question.IsObject() {
			collector.collectSystemOneText(question, state)
			return true
		}
		question.ForEach(func(field, value gjson.Result) bool {
			switch field.String() {
			case "type":
				return true
			case "instructions", "criteria":
			default:
				collector.addUnfilteredText(state, field.String())
			}
			collector.collectSystemOneText(value, state)
			return true
		})
		return true
	})
	root.ForEach(func(field, value gjson.Result) bool {
		switch field.String() {
		case "model", "stream", "state", "questions":
			return true
		}
		collector.addUnfilteredText(state, field.String())
		collector.collectSystemOneText(value, state)
		return true
	})
	collector.collectSystemOneText(root.Get("state"), state)
}

func (collector moderationTextCollector) collectSystemOneText(value gjson.Result, state *moderationExtractState) {
	switch {
	case !value.Exists():
		return
	case value.Type == gjson.String:
		collector.addUnfilteredText(state, value.String())
	case value.IsArray():
		value.ForEach(func(_, child gjson.Result) bool {
			collector.collectSystemOneText(child, state)
			return true
		})
	case value.IsObject():
		value.ForEach(func(key, child gjson.Result) bool {
			collector.addUnfilteredText(state, key.String())
			collector.collectSystemOneText(child, state)
			return true
		})
	}
}

func lastArrayElement(arr gjson.Result) (gjson.Result, bool) {
	var last gjson.Result
	found := false
	arr.ForEach(func(_, item gjson.Result) bool {
		last = item
		found = true
		return true
	})
	return last, found
}

// lastAnthropicNonSystemMessage returns the last message whose role is not
// "system" without allocating a slice for the full history. In the common case
// (0 or 1 trailing system message) it inspects role on at most the last 2 items.
func lastAnthropicNonSystemMessage(messages gjson.Result) (gjson.Result, bool) {
	var prev, last gjson.Result
	count := 0
	messages.ForEach(func(_, item gjson.Result) bool {
		prev = last
		last = item
		count++
		return true
	})
	if count == 0 {
		return gjson.Result{}, false
	}
	if strings.ToLower(strings.TrimSpace(last.Get("role").String())) != "system" {
		return last, true
	}
	if count == 1 {
		return gjson.Result{}, false
	}
	if strings.ToLower(strings.TrimSpace(prev.Get("role").String())) != "system" {
		return prev, true
	}
	if count == 2 {
		return gjson.Result{}, false
	}
	var lastNonSystem gjson.Result
	found := false
	messages.ForEach(func(_, item gjson.Result) bool {
		if strings.ToLower(strings.TrimSpace(item.Get("role").String())) != "system" {
			lastNonSystem = item
			found = true
		}
		return true
	})
	return lastNonSystem, found
}

func (collector moderationTextCollector) collectLastRoleMessage(messages gjson.Result, role string, state *moderationExtractState) {
	if !messages.IsArray() {
		return
	}
	last, ok := lastArrayElement(messages)
	if !ok {
		return
	}
	var roleVal, contentVal gjson.Result
	last.ForEach(func(k, v gjson.Result) bool {
		switch k.String() {
		case "role":
			roleVal = v
		case "content":
			contentVal = v
		}
		return true
	})
	if strings.ToLower(strings.TrimSpace(roleVal.String())) != role {
		return
	}
	if contentVal.Exists() {
		collector.collectContentValue(contentVal, state)
	}
}

func (collector moderationTextCollector) collectLastAnthropicUserMessage(messages gjson.Result, state *moderationExtractState) {
	if !messages.IsArray() {
		return
	}
	// Anthropic requests may append a system message after the user turn. It
	// does not represent a new model/tool turn, so retain the latest user
	// content while continuing to reject assistant/tool-ended loops.
	target, ok := lastAnthropicNonSystemMessage(messages)
	if !ok {
		return
	}
	var roleVal, contentVal gjson.Result
	target.ForEach(func(k, v gjson.Result) bool {
		switch k.String() {
		case "role":
			roleVal = v
		case "content":
			contentVal = v
		}
		return true
	})
	if strings.ToLower(strings.TrimSpace(roleVal.String())) != "user" {
		return
	}
	if contentVal.Exists() {
		collector.collectAnthropicUserContentValue(contentVal, state)
	}
}

func (collector moderationTextCollector) collectAnthropicUserContentValue(value gjson.Result, state *moderationExtractState) {
	switch {
	case !value.Exists():
		return
	case value.Type == gjson.String:
		collector.addModerationText(state, value.String())
	case value.IsArray():
		value.ForEach(func(_, item gjson.Result) bool {
			collector.collectAnthropicUserContentValue(item, state)
			return true
		})
	case value.IsObject():
		var typeVal, textVal, contentVal gjson.Result
		value.ForEach(func(k, v gjson.Result) bool {
			switch k.String() {
			case "type":
				typeVal = v
			case "text":
				textVal = v
			case "content":
				contentVal = v
			}
			return true
		})
		typ := strings.ToLower(strings.TrimSpace(typeVal.String()))
		switch typ {
		case "", "text", "input_text", "message":
			if textVal.Exists() {
				collector.addModerationText(state, textVal.String())
			}
			if contentVal.Exists() {
				collector.collectAnthropicUserContentValue(contentVal, state)
			}
		case "image_url", "input_image", "image":
			if collector.imageMode != moderationImagesSkip {
				collector.collectContentValue(value, state)
			}
		}
	}
}

func (collector moderationTextCollector) collectLastResponsesInput(input gjson.Result, state *moderationExtractState) {
	switch {
	case !input.Exists():
		return
	case input.Type == gjson.String:
		collector.addModerationText(state, input.String())
	case input.IsArray():
		last, ok := lastArrayElement(input)
		if !ok {
			return
		}
		collector.collectResponsesItem(last, state)
	case input.IsObject():
		collector.collectResponsesItem(input, state)
	}
}

func (collector moderationTextCollector) collectResponsesItem(item gjson.Result, state *moderationExtractState) {
	// 数组里的裸字符串项等同于一条用户文本。WebSocket 当前轮故障切换重放时，
	// 原本为字符串的 input 会被归一化成这种形态；不识别它就等于放行未审内容。
	if item.Type == gjson.String {
		collector.addModerationText(state, item.String())
		return
	}
	var roleVal, contentVal, typeVal, textVal gjson.Result
	item.ForEach(func(k, v gjson.Result) bool {
		switch k.String() {
		case "role":
			roleVal = v
		case "content":
			contentVal = v
		case "type":
			typeVal = v
		case "text":
			textVal = v
		}
		return true
	})
	role := strings.ToLower(strings.TrimSpace(roleVal.String()))
	if role != "" && role != "user" {
		return
	}
	if contentVal.Exists() {
		collector.collectContentValue(contentVal, state)
	}
	if typeVal.String() == "input_text" || textVal.Exists() {
		collector.collectContentValue(item, state)
	}
}

func (collector moderationTextCollector) collectLastGeminiContent(contents gjson.Result, state *moderationExtractState) {
	if !contents.IsArray() {
		return
	}
	last, ok := lastArrayElement(contents)
	if !ok {
		return
	}
	var roleVal, partsVal gjson.Result
	last.ForEach(func(k, v gjson.Result) bool {
		switch k.String() {
		case "role":
			roleVal = v
		case "parts":
			partsVal = v
		}
		return true
	})
	role := strings.ToLower(strings.TrimSpace(roleVal.String()))
	if role != "" && role != "user" {
		return
	}
	if partsVal.IsArray() {
		partsVal.ForEach(func(_, part gjson.Result) bool {
			collector.collectGeminiPart(part, state)
			return true
		})
	}
}

func (collector moderationTextCollector) collectGeminiPart(part gjson.Result, state *moderationExtractState) {
	if !part.IsObject() {
		return
	}
	checkImages := collector.imageMode == moderationImagesExtract ||
		(collector.imageMode == moderationImagesCountOnly && state.skippedImages < maxContentModerationInputImages)
	var textVal, inlineDataSnake, inlineDataCamel, fileDataSnake, fileDataCamel gjson.Result
	part.ForEach(func(k, v gjson.Result) bool {
		switch k.String() {
		case "text":
			textVal = v
		case "inline_data":
			if checkImages {
				inlineDataSnake = v
			}
		case "inlineData":
			if checkImages {
				inlineDataCamel = v
			}
		case "file_data":
			if checkImages {
				fileDataSnake = v
			}
		case "fileData":
			if checkImages {
				fileDataCamel = v
			}
		}
		return true
	})
	if textVal.Exists() {
		collector.addModerationText(state, textVal.String())
	}
	if !checkImages {
		return
	}
	if collector.imageMode == moderationImagesCountOnly {
		if geminiInlineDataPresent(inlineDataSnake, "mime_type") ||
			geminiInlineDataPresent(inlineDataCamel, "mimeType") ||
			(fileDataSnake.IsObject() && isSupportedModerationImageResult(fileDataSnake.Get("file_uri"))) ||
			(fileDataCamel.IsObject() && isSupportedModerationImageResult(fileDataCamel.Get("fileUri"))) {
			state.skippedImages++
		}
		return
	}
	if inlineDataSnake.IsObject() {
		addModerationImageData(&state.images, inlineDataSnake.Get("mime_type").String(), inlineDataSnake.Get("data").String())
	}
	if inlineDataCamel.IsObject() {
		addModerationImageData(&state.images, inlineDataCamel.Get("mimeType").String(), inlineDataCamel.Get("data").String())
	}
	if fileDataSnake.IsObject() {
		addModerationImage(&state.images, fileDataSnake.Get("file_uri").String())
	}
	if fileDataCamel.IsObject() {
		addModerationImage(&state.images, fileDataCamel.Get("fileUri").String())
	}
}

func geminiInlineDataPresent(inlineData gjson.Result, mimeField string) bool {
	if !inlineData.IsObject() {
		return false
	}
	var mimeVal, dataVal gjson.Result
	inlineData.ForEach(func(k, v gjson.Result) bool {
		switch k.String() {
		case mimeField:
			mimeVal = v
		case "data":
			dataVal = v
		}
		return true
	})
	return hasNonBlankJSONString(mimeVal) && hasNonBlankJSONString(dataVal)
}

func (collector moderationTextCollector) collectContentValue(value gjson.Result, state *moderationExtractState) {
	switch {
	case !value.Exists():
		return
	case value.Type == gjson.String:
		collector.addModerationText(state, value.String())
	case value.IsArray():
		value.ForEach(func(_, item gjson.Result) bool {
			collector.collectContentValue(item, state)
			return true
		})
	case value.IsObject():
		checkImages := collector.imageMode == moderationImagesExtract ||
			(collector.imageMode == moderationImagesCountOnly && state.skippedImages < maxContentModerationInputImages)
		var (
			typeVal, textVal, contentVal             gjson.Result
			imageURLVal, urlVal, sourceVal           gjson.Result
			mediaTypeVal, mimeTypeVal, mimeTypeCamel gjson.Result
			dataVal, base64Val                       gjson.Result
		)
		value.ForEach(func(k, v gjson.Result) bool {
			switch k.String() {
			case "type":
				typeVal = v
			case "text":
				textVal = v
			case "content":
				contentVal = v
			case "image_url":
				if checkImages {
					imageURLVal = v
				}
			case "url":
				if checkImages {
					urlVal = v
				}
			case "source":
				if checkImages {
					sourceVal = v
				}
			case "media_type":
				if checkImages {
					mediaTypeVal = v
				}
			case "mime_type":
				if checkImages {
					mimeTypeVal = v
				}
			case "mimeType":
				if checkImages {
					mimeTypeCamel = v
				}
			case "data":
				if checkImages {
					dataVal = v
				}
			case "base64":
				if checkImages {
					base64Val = v
				}
			}
			return true
		})

		if checkImages {
			if collector.imageMode == moderationImagesCountOnly {
				if contentObjectHasImage(imageURLVal, urlVal, sourceVal, mediaTypeVal, mimeTypeVal, mimeTypeCamel, dataVal, base64Val) {
					state.skippedImages++
				}
			} else {
				collectContentObjectImages(&state.images, imageURLVal, urlVal, sourceVal, mediaTypeVal, mimeTypeVal, mimeTypeCamel, dataVal, base64Val)
			}
		}

		typ := strings.ToLower(strings.TrimSpace(typeVal.String()))
		switch typ {
		case "", "text", "input_text", "message":
			if textVal.Exists() {
				collector.addModerationText(state, textVal.String())
			}
			if contentVal.Exists() {
				collector.collectContentValue(contentVal, state)
			}
		case "image_url", "input_image", "image":
		}
	}
}

func collectContentObjectImages(images *[]string, imageURLVal, urlVal, sourceVal, mediaTypeVal, mimeTypeVal, mimeTypeCamel, dataVal, base64Val gjson.Result) {
	if imageURLVal.Exists() {
		if imageURLVal.IsObject() {
			addModerationImage(images, imageURLVal.Get("url").String())
		} else if imageURLVal.Type == gjson.String {
			addModerationImage(images, imageURLVal.String())
		}
	}
	if urlVal.Type == gjson.String {
		addModerationImage(images, urlVal.String())
	}
	var srcDataStr string
	if sourceVal.IsObject() {
		var srcURL, srcMediaType, srcMediaTypeCamel, srcData gjson.Result
		sourceVal.ForEach(func(k, v gjson.Result) bool {
			switch k.String() {
			case "url":
				srcURL = v
			case "media_type":
				srcMediaType = v
			case "mediaType":
				srcMediaTypeCamel = v
			case "data":
				srcData = v
			}
			return true
		})
		// Anthropic URL image sources ({"type":"url","url":...}) are forwarded
		// upstream as-is, so they must be moderated like any other image URL.
		if srcURL.Type == gjson.String {
			addModerationImage(images, srcURL.String())
		}
		if srcData.Type == gjson.String {
			srcDataStr = strings.TrimSpace(srcData.String())
			if srcDataStr != "" {
				if srcMediaType.Type == gjson.String {
					addModerationImageDataTrimmed(images, srcMediaType.String(), srcDataStr)
				}
				if srcMediaTypeCamel.Type == gjson.String {
					addModerationImageDataTrimmed(images, srcMediaTypeCamel.String(), srcDataStr)
				}
			}
		}
	}
	var dataStr string
	if dataVal.Type == gjson.String {
		dataStr = strings.TrimSpace(dataVal.String())
		if dataStr != "" {
			if mediaTypeVal.Type == gjson.String {
				addModerationImageDataTrimmed(images, mediaTypeVal.String(), dataStr)
			}
			if mimeTypeVal.Type == gjson.String {
				addModerationImageDataTrimmed(images, mimeTypeVal.String(), dataStr)
			}
			if mimeTypeCamel.Type == gjson.String {
				addModerationImageDataTrimmed(images, mimeTypeCamel.String(), dataStr)
			}
		}
	}
	if srcDataStr != "" {
		addModerationImageTrimmed(images, srcDataStr)
	}
	if dataStr != "" {
		addModerationImageTrimmed(images, dataStr)
	}
	if base64Val.Type == gjson.String {
		addModerationImage(images, base64Val.String())
	}
}

func contentObjectHasImage(imageURLVal, urlVal, sourceVal, mediaTypeVal, mimeTypeVal, mimeTypeCamel, dataVal, base64Val gjson.Result) bool {
	if imageURLVal.Exists() {
		if imageURLVal.IsObject() {
			if isSupportedModerationImageResult(imageURLVal.Get("url")) {
				return true
			}
		} else if isSupportedModerationImageResult(imageURLVal) {
			return true
		}
	}
	if isSupportedModerationImageResult(urlVal) {
		return true
	}
	if sourceVal.IsObject() {
		var srcURL, srcMediaType, srcMediaTypeCamel, srcData gjson.Result
		sourceVal.ForEach(func(k, v gjson.Result) bool {
			switch k.String() {
			case "url":
				srcURL = v
			case "media_type":
				srcMediaType = v
			case "mediaType":
				srcMediaTypeCamel = v
			case "data":
				srcData = v
			}
			return true
		})
		if isSupportedModerationImageResult(srcURL) {
			return true
		}
		if hasNonBlankJSONString(srcData) {
			if hasNonBlankJSONString(srcMediaType) || hasNonBlankJSONString(srcMediaTypeCamel) || isSupportedModerationImageResult(srcData) {
				return true
			}
		}
	}
	if hasNonBlankJSONString(dataVal) {
		if hasNonBlankJSONString(mediaTypeVal) || hasNonBlankJSONString(mimeTypeVal) || hasNonBlankJSONString(mimeTypeCamel) || isSupportedModerationImageResult(dataVal) {
			return true
		}
	}
	return isSupportedModerationImageResult(base64Val)
}

func isSupportedModerationImageURL(image string) bool {
	return strings.HasPrefix(image, "data:") || strings.HasPrefix(image, "http://") || strings.HasPrefix(image, "https://")
}

// isSupportedModerationImageResult inspects the raw JSON string prefix without
// decoding/copying multi-MB base64 payloads in the common unescaped case.
func isSupportedModerationImageResult(res gjson.Result) bool {
	if res.Type != gjson.String {
		return false
	}
	raw := res.Raw
	if len(raw) < 7 || raw[0] != '"' || raw[len(raw)-1] != '"' {
		return isSupportedModerationImageURL(strings.TrimSpace(res.String()))
	}
	inner := raw[1 : len(raw)-1]
	i := 0
	for i < len(inner) && (inner[i] == ' ' || inner[i] == '\t' || inner[i] == '\n' || inner[i] == '\r') {
		i++
	}
	if i >= len(inner) {
		return false
	}
	rem := inner[i:]
	if strings.HasPrefix(rem, "data:") || strings.HasPrefix(rem, "http://") || strings.HasPrefix(rem, "https://") ||
		strings.HasPrefix(rem, `http:\/\/`) || strings.HasPrefix(rem, `https:\/\/`) {
		return true
	}
	if rem[0] == '\\' {
		return isSupportedModerationImageURL(strings.TrimSpace(res.String()))
	}
	return false
}

// hasNonBlankJSONString checks whether a JSON string contains at least one
// non-whitespace character without unescaping or copying large base64 strings.
func hasNonBlankJSONString(res gjson.Result) bool {
	if res.Type != gjson.String {
		return false
	}
	raw := res.Raw
	if len(raw) <= 2 || raw[0] != '"' || raw[len(raw)-1] != '"' {
		return strings.TrimSpace(res.String()) != ""
	}
	inner := raw[1 : len(raw)-1]
	for i := 0; i < len(inner); i++ {
		c := inner[i]
		if c == ' ' || c == '\t' || c == '\n' || c == '\r' {
			continue
		}
		if c == '\\' {
			return strings.TrimSpace(res.String()) != ""
		}
		return true
	}
	return false
}

func addModerationImageData(images *[]string, mimeType string, data string) {
	data = strings.TrimSpace(data)
	if data == "" {
		return
	}
	addModerationImageDataTrimmed(images, mimeType, data)
}

func addModerationImageDataTrimmed(images *[]string, mimeType string, trimmedData string) {
	mimeType = strings.TrimSpace(mimeType)
	if mimeType == "" || trimmedData == "" {
		return
	}
	*images = append(*images, "data:"+mimeType+";base64,"+trimmedData)
}

func addModerationImage(images *[]string, image string) {
	addModerationImageTrimmed(images, strings.TrimSpace(image))
}

func addModerationImageTrimmed(images *[]string, trimmedImage string) {
	if trimmedImage == "" {
		return
	}
	if isSupportedModerationImageURL(trimmedImage) {
		*images = append(*images, trimmedImage)
	}
}

func normalizeModerationImages(images []string) []string {
	if len(images) == 0 {
		return []string{}
	}
	if len(images) == 1 {
		img := strings.TrimSpace(images[0])
		if img == "" {
			return []string{}
		}
		return []string{img}
	}
	out := make([]string, 0, len(images))
	seen := make(map[string]struct{}, len(images))
	for _, image := range images {
		image = strings.TrimSpace(image)
		if image == "" {
			continue
		}
		if _, ok := seen[image]; ok {
			continue
		}
		seen[image] = struct{}{}
		out = append(out, image)
	}
	return out
}

func limitContentModerationImages(images []string) []string {
	if len(images) <= maxContentModerationInputImages {
		return images
	}
	idx, err := rand.Int(rand.Reader, big.NewInt(int64(len(images))))
	if err != nil {
		return images[:maxContentModerationInputImages]
	}
	return []string{images[int(idx.Int64())]}
}

func (collector moderationTextCollector) addUnfilteredText(state *moderationExtractState, text string) {
	text = strings.TrimSpace(text)
	if text == "" {
		return
	}
	if collector.dual {
		state.keywordParts = append(state.keywordParts, text)
	}
	state.semanticParts = append(state.semanticParts, text)
}

func (collector moderationTextCollector) addModerationText(state *moderationExtractState, text string) {
	text = strings.TrimSpace(text)
	if text == "" {
		return
	}
	if collector.dual {
		state.keywordParts = append(state.keywordParts, text)
		if !strings.Contains(text, "<system-reminder>") {
			state.semanticParts = append(state.semanticParts, text)
		}
		return
	}
	if collector.filterReminders && strings.Contains(text, "<system-reminder>") {
		return
	}
	state.semanticParts = append(state.semanticParts, text)
}

func normalizeContentModerationText(text string) string {
	if text == "" {
		return ""
	}
	return strings.Join(strings.Fields(strings.TrimSpace(text)), " ")
}
