package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/whiteboard-app/backend/internal/models"
)

// ─── Color Mapping ───

var miroColorMap = map[string]string{
	"light_yellow": "#FEF3C7",
	"yellow":       "#FDE68A",
	"light_green":  "#D1FAE5",
	"green":        "#6EE7B7",
	"light_blue":   "#DBEAFE",
	"blue":         "#3B82F6",
	"light_pink":   "#FCE7F3",
	"pink":         "#F472B6",
	"light_purple": "#EDE9FE",
	"purple":       "#8B5CF6",
	"light_red":    "#FEE2E2",
	"red":          "#EF4444",
	"orange":       "#FDBA74",
	"grey":         "#9CA3AF",
	"black":        "#111827",
	"white":        "#FFFFFF",
	"transparent":  "transparent",
}

func miroColorToCSS(color string) string {
	if css, ok := miroColorMap[color]; ok {
		return css
	}
	if color != "" {
		return color // Already a CSS color
	}
	return "#FFFFFF"
}

// ─── Miro Data Structures (for parsing) ───

type miroBoard struct {
	ID    string     `json:"id"`
	Name  string     `json:"name"`
	Items []miroItem `json:"items"`
}

type miroItem struct {
	ID       string          `json:"id"`
	Type     string          `json:"type"`
	Data     json.RawMessage `json:"data"`
	Position miroPosition    `json:"position"`
	Geometry miroGeometry    `json:"geometry"`
	Style    miroStyle       `json:"style"`
	Content  string          `json:"content"`
}

type miroPosition struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Origin string  `json:"origin"` // "center" or "top-left"
}

type miroGeometry struct {
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

type miroStyle struct {
	FillColor         string  `json:"fillColor"`
	BorderColor       string  `json:"borderColor"`
	BorderStyle       string  `json:"borderStyle"`
	BorderWidth       float64 `json:"borderWidth"`
	FontFamily        string  `json:"fontFamily"`
	FontSize          float64 `json:"fontSize"`
	TextAlign         string  `json:"textAlign"`
	TextAlignVertical string  `json:"textAlignVertical"`
	Color             string  `json:"color"`
	LineType          string  `json:"lineType"`
	LineEndType       string  `json:"lineEndType"`
	LineStartType     string  `json:"lineStartType"`
	BackgroundColor   string  `json:"backgroundColor"`
}

type miroStickyData struct {
	Content string `json:"content"`
}

type miroTextData struct {
	Content string `json:"content"`
}

type miroShapeData struct {
	Content string `json:"content"`
	Shape   string `json:"shape"`
}

type miroImageData struct {
	ImageURL string `json:"imageUrl"`
}

type miroLineData struct {
	Caption       string `json:"caption"`
	StartPosition string `json:"startPosition"`
	EndPosition   string `json:"endPosition"`
	StartItemID   string `json:"startItem"`
	EndItemID     string `json:"endItem"`
}

type miroConnectorData struct {
	Caption        string          `json:"caption"`
	StartItemID    string          `json:"startItem"`
	EndItemID      string          `json:"endItem"`
	StartPosition  string          `json:"startPosition"`
	EndPosition    string          `json:"endPosition"`
	StartSnapPoint json.RawMessage `json:"startSnapPoint"`
	EndSnapPoint   json.RawMessage `json:"endSnapPoint"`
}

// ─── tldraw output structures ───

type tldrawSnapshot struct {
	Store map[string]interface{} `json:"store"`
}

// ─── Converter ───

// ConvertMiroToTldraw converts Miro board data to a tldraw v2 snapshot.
func ConvertMiroToTldraw(miroData json.RawMessage) (json.RawMessage, int, error) {
	var board miroBoard
	if err := json.Unmarshal(miroData, &board); err != nil {
		return nil, 0, fmt.Errorf("invalid Miro JSON: %w", err)
	}

	snapshot := &tldrawSnapshot{
		Store: make(map[string]interface{}),
	}

	// Track Miro item ID → tldraw shape ID mapping for connectors
	idMap := make(map[string]string)

	for _, item := range board.Items {
		shapeID := uuid.New().String()
		idMap[item.ID] = shapeID

		var shape map[string]interface{}

		switch item.Type {
		case "sticky_note":
			shape = convertStickyNote(item, shapeID)
		case "text":
			shape = convertText(item, shapeID)
		case "shape":
			shape = convertShape(item, shapeID)
		case "line":
			shape = convertLine(item, shapeID, idMap)
		case "connector":
			shape = convertConnector(item, shapeID, idMap)
		case "image":
			shape = convertImage(item, shapeID)
		case "frame":
			shape = convertFrame(item, shapeID)
		case "card":
			shape = convertCard(item, shapeID)
		case "embed":
			shape = convertEmbed(item, shapeID)
		default:
			// Skip unknown types
			continue
		}

		if shape != nil {
			snapshot.Store[shapeID] = shape
		}
	}

	result, err := json.Marshal(snapshot)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to marshal tldraw snapshot: %w", err)
	}

	return result, len(snapshot.Store), nil
}

func convertPosition(item miroItem) (x, y float64) {
	x = item.Position.X
	y = item.Position.Y
	if item.Position.Origin == "center" {
		x = x - item.Geometry.Width/2
		y = y - item.Geometry.Height/2
	}
	return x, y
}

func convertStickyNote(item miroItem, shapeID string) map[string]interface{} {
	var data miroStickyData
	if item.Data != nil {
		json.Unmarshal(item.Data, &data)
	}
	if data.Content == "" {
		data.Content = item.Content
	}

	x, y := convertPosition(item)
	fillColor := miroColorToCSS(item.Style.FillColor)
	if fillColor == "transparent" || fillColor == "#FFFFFF" {
		fillColor = "#FEF3C7" // Default sticky note yellow
	}

	return map[string]interface{}{
		"id":       shapeID,
		"typeName": "shape",
		"type":     "geo",
		"x":        x,
		"y":        y,
		"rotation": 0,
		"index":    "a1",
		"parentId": "page:page",
		"isLocked": false,
		"opacity":  1,
		"props": map[string]interface{}{
			"geo":           "rectangle",
			"w":             item.Geometry.Width,
			"h":             item.Geometry.Height,
			"color":         "black",
			"fill":          "semi",
			"dash":          "draw",
			"fillColor":     fillColor,
			"size":          "m",
			"text":          data.Content,
			"font":          "draw",
			"textAlign":     "middle",
			"verticalAlign": "middle",
			"growY":         0,
			"url":           "",
		},
		"meta": map[string]interface{}{},
	}
}

func convertText(item miroItem, shapeID string) map[string]interface{} {
	var data miroTextData
	if item.Data != nil {
		json.Unmarshal(item.Data, &data)
	}
	if data.Content == "" {
		data.Content = item.Content
	}

	x, y := convertPosition(item)
	fontSize := "m"
	if item.Style.FontSize > 36 {
		fontSize = "xl"
	} else if item.Style.FontSize > 24 {
		fontSize = "l"
	} else if item.Style.FontSize < 14 {
		fontSize = "s"
	}

	return map[string]interface{}{
		"id":       shapeID,
		"typeName": "shape",
		"type":     "text",
		"x":        x,
		"y":        y,
		"rotation": 0,
		"index":    "a1",
		"parentId": "page:page",
		"isLocked": false,
		"opacity":  1,
		"props": map[string]interface{}{
			"color":     miroColorToCSS(item.Style.Color),
			"size":      fontSize,
			"text":      data.Content,
			"font":      "sans",
			"textAlign": item.Style.TextAlign,
			"w":         item.Geometry.Width,
			"autoSize":  true,
			"growY":     0,
		},
		"meta": map[string]interface{}{},
	}
}

func convertShape(item miroItem, shapeID string) map[string]interface{} {
	var data miroShapeData
	if item.Data != nil {
		json.Unmarshal(item.Data, &data)
	}

	x, y := convertPosition(item)

	geoType := "rectangle"
	switch data.Shape {
	case "circle", "ellipse":
		geoType = "ellipse"
	case "triangle":
		geoType = "triangle"
	case "rhombus", "diamond":
		geoType = "diamond"
	case "hexagon":
		geoType = "hexagon"
	case "cloud":
		geoType = "cloud"
	case "star":
		geoType = "star"
	case "arrow", "right_arrow", "left_arrow":
		geoType = "arrow"
	default:
		geoType = "rectangle"
	}

	fillColor := miroColorToCSS(item.Style.FillColor)
	borderColor := miroColorToCSS(item.Style.BorderColor)

	return map[string]interface{}{
		"id":       shapeID,
		"typeName": "shape",
		"type":     "geo",
		"x":        x,
		"y":        y,
		"rotation": 0,
		"index":    "a1",
		"parentId": "page:page",
		"isLocked": false,
		"opacity":  1,
		"props": map[string]interface{}{
			"geo":           geoType,
			"w":             item.Geometry.Width,
			"h":             item.Geometry.Height,
			"color":         borderColor,
			"fill":          "semi",
			"dash":          "draw",
			"fillColor":     fillColor,
			"size":          "m",
			"text":          data.Content,
			"font":          "sans",
			"textAlign":     "middle",
			"verticalAlign": "middle",
			"growY":         0,
			"url":           "",
		},
		"meta": map[string]interface{}{},
	}
}

func convertLine(item miroItem, shapeID string, idMap map[string]string) map[string]interface{} {
	var data miroLineData
	if item.Data != nil {
		json.Unmarshal(item.Data, &data)
	}

	x, y := convertPosition(item)

	arrowheadStart := "none"
	arrowheadEnd := "none"
	if item.Style.LineStartType == "filled_triangle" || item.Style.LineStartType == "arrow" {
		arrowheadStart = "arrow"
	}
	if item.Style.LineEndType == "filled_triangle" || item.Style.LineEndType == "arrow" {
		arrowheadEnd = "arrow"
	}

	return map[string]interface{}{
		"id":       shapeID,
		"typeName": "shape",
		"type":     "arrow",
		"x":        x,
		"y":        y,
		"rotation": 0,
		"index":    "a1",
		"parentId": "page:page",
		"isLocked": false,
		"opacity":  1,
		"props": map[string]interface{}{
			"color":           miroColorToCSS(item.Style.BorderColor),
			"fill":            "none",
			"dash":            "draw",
			"size":            "m",
			"arrowheadStart":  arrowheadStart,
			"arrowheadEnd":    arrowheadEnd,
			"edge":            "straight",
			"bend":            0,
			"spline":          "line",
			"text":            data.Caption,
			"font":            "sans",
			"textAlign":       "middle",
			"startArrowId":    "",
			"endArrowId":      "",
		},
		"meta": map[string]interface{}{},
	}
}

func convertConnector(item miroItem, shapeID string, idMap map[string]string) map[string]interface{} {
	var data miroConnectorData
	if item.Data != nil {
		json.Unmarshal(item.Data, &data)
	}

	x, y := convertPosition(item)

	startID := ""
	if data.StartItemID != "" {
		if id, ok := idMap[data.StartItemID]; ok {
			startID = id
		}
	}
	endID := ""
	if data.EndItemID != "" {
		if id, ok := idMap[data.EndItemID]; ok {
			endID = id
		}
	}

	return map[string]interface{}{
		"id":       shapeID,
		"typeName": "shape",
		"type":     "arrow",
		"x":        x,
		"y":        y,
		"rotation": 0,
		"index":    "a1",
		"parentId": "page:page",
		"isLocked": false,
		"opacity":  1,
		"props": map[string]interface{}{
			"color":           miroColorToCSS(item.Style.BorderColor),
			"fill":            "none",
			"dash":            "draw",
			"size":            "m",
			"arrowheadStart":  "arrow",
			"arrowheadEnd":    "arrow",
			"edge":            "straight",
			"bend":            0,
			"spline":          "line",
			"text":            data.Caption,
			"font":            "sans",
			"textAlign":       "middle",
			"startArrowId":    startID,
			"endArrowId":      endID,
		},
		"meta": map[string]interface{}{},
	}
}

func convertImage(item miroItem, shapeID string) map[string]interface{} {
	var data miroImageData
	if item.Data != nil {
		json.Unmarshal(item.Data, &data)
	}

	x, y := convertPosition(item)

	return map[string]interface{}{
		"id":       shapeID,
		"typeName": "shape",
		"type":     "image",
		"x":        x,
		"y":        y,
		"rotation": 0,
		"index":    "a1",
		"parentId": "page:page",
		"isLocked": false,
		"opacity":  1,
		"props": map[string]interface{}{
			"w":         item.Geometry.Width,
			"h":         item.Geometry.Height,
			"assetId":   "",
			"url":       data.ImageURL,
			"crop":      nil,
			"objectFit": "cover",
		},
		"meta": map[string]interface{}{},
	}
}

func convertFrame(item miroItem, shapeID string) map[string]interface{} {
	x, y := convertPosition(item)

	return map[string]interface{}{
		"id":       shapeID,
		"typeName": "shape",
		"type":     "frame",
		"x":        x,
		"y":        y,
		"rotation": 0,
		"index":    "a1",
		"parentId": "page:page",
		"isLocked": false,
		"opacity":  1,
		"props": map[string]interface{}{
			"w":     item.Geometry.Width,
			"h":     item.Geometry.Height,
			"name":  item.Content,
			"color": miroColorToCSS(item.Style.FillColor),
		},
		"meta": map[string]interface{}{},
	}
}

func convertCard(item miroItem, shapeID string) map[string]interface{} {
	var data miroStickyData
	if item.Data != nil {
		json.Unmarshal(item.Data, &data)
	}
	if data.Content == "" {
		data.Content = item.Content
	}

	x, y := convertPosition(item)

	return map[string]interface{}{
		"id":       shapeID,
		"typeName": "shape",
		"type":     "geo",
		"x":        x,
		"y":        y,
		"rotation": 0,
		"index":    "a1",
		"parentId": "page:page",
		"isLocked": false,
		"opacity":  1,
		"props": map[string]interface{}{
			"geo":           "rectangle",
			"w":             item.Geometry.Width,
			"h":             item.Geometry.Height,
			"color":         "black",
			"fill":          "semi",
			"dash":          "draw",
			"fillColor":     miroColorToCSS(item.Style.BackgroundColor),
			"size":          "m",
			"text":          data.Content,
			"font":          "sans",
			"textAlign":     "middle",
			"verticalAlign": "top",
			"growY":         0,
			"url":           "",
		},
		"meta": map[string]interface{}{},
	}
}

func convertEmbed(item miroItem, shapeID string) map[string]interface{} {
	x, y := convertPosition(item)

	return map[string]interface{}{
		"id":       shapeID,
		"typeName": "shape",
		"type":     "embed",
		"x":        x,
		"y":        y,
		"rotation": 0,
		"index":    "a1",
		"parentId": "page:page",
		"isLocked": false,
		"opacity":  1,
		"props": map[string]interface{}{
			"w":   item.Geometry.Width,
			"h":   item.Geometry.Height,
			"url": item.Content,
		},
		"meta": map[string]interface{}{},
	}
}

// ─── Miro API Client ───

const miroAPIBase = "https://api.miro.com/v2"

// ListMiroBoards fetches the list of boards from Miro API.
func (s *Service) ListMiroBoards(ctx context.Context, accessToken string) ([]models.MiroBoardInfo, error) {
	url := fmt.Sprintf("%s/boards?limit=50", miroAPIBase)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("miro API request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("miro API returned %d: %s", resp.StatusCode, string(body))
	}

	var result models.MiroBoardListResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode Miro response: %w", err)
	}

	return result.Data, nil
}

// FetchMiroBoard fetches a single board's items from Miro API.
func (s *Service) FetchMiroBoard(ctx context.Context, accessToken, boardID string) (json.RawMessage, error) {
	// First get board info
	boardURL := fmt.Sprintf("%s/boards/%s", miroAPIBase, boardID)
	req, err := http.NewRequestWithContext(ctx, "GET", boardURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("miro API request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("miro API returned %d: %s", resp.StatusCode, string(body))
	}

	var boardInfo struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&boardInfo); err != nil {
		return nil, fmt.Errorf("failed to decode board info: %w", err)
	}

	// Now fetch all items with pagination
	var allItems []miroItem
	offset := 0
	limit := 100

	for {
		itemsURL := fmt.Sprintf("%s/boards/%s/items?limit=%d&offset=%d", miroAPIBase, boardID, limit, offset)
		req, err := http.NewRequestWithContext(ctx, "GET", itemsURL, nil)
		if err != nil {
			return nil, fmt.Errorf("create items request: %w", err)
		}
		req.Header.Set("Authorization", "Bearer "+accessToken)
		req.Header.Set("Accept", "application/json")

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return nil, fmt.Errorf("miro API items request failed: %w", err)
		}

		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			break
		}

		var itemsResp struct {
			Data  []miroItem `json:"data"`
			Size  int        `json:"size"`
			Total int        `json:"total"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&itemsResp); err != nil {
			resp.Body.Close()
			return nil, fmt.Errorf("failed to decode items: %w", err)
		}
		resp.Body.Close()

		allItems = append(allItems, itemsResp.Data...)

		if len(allItems) >= itemsResp.Total || itemsResp.Size < limit {
			break
		}
		offset += limit
	}

	// Build the Miro board structure
	board := miroBoard{
		ID:    boardInfo.ID,
		Name:  boardInfo.Name,
		Items: allItems,
	}

	result, err := json.Marshal(board)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal board: %w", err)
	}

	return result, nil
}

// ─── Import Orchestration ───

// ImportMiroFile imports a Miro board from a JSON file upload.
func (s *Service) ImportMiroFile(ctx context.Context, userID, workspaceID string, fileData json.RawMessage) (*models.MiroImportDTO, error) {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID")
	}
	wsid, err := uuid.Parse(workspaceID)
	if err != nil {
		return nil, fmt.Errorf("invalid workspace ID")
	}

	if !s.isWorkspaceEditorOrAbove(ctx, userID, wsid) {
		return nil, fmt.Errorf("editor access required")
	}

	// Convert Miro data to tldraw format
	tldrawData, itemsCount, err := ConvertMiroToTldraw(fileData)
	if err != nil {
		return nil, fmt.Errorf("failed to convert Miro data: %w", err)
	}

	// Extract board name from Miro data
	var miroBoard struct {
		Name string `json:"name"`
	}
	json.Unmarshal(fileData, &miroBoard)
	boardName := miroBoard.Name
	if boardName == "" {
		boardName = "Imported from Miro"
	}

	// Create the board
	board := &models.Board{
		ID:          uuid.New(),
		WorkspaceID: wsid,
		Title:       boardName,
		Data:        tldrawData,
		CreatedBy:   uid,
		UpdatedBy:   &uid,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.repo.Board.Create(ctx, board); err != nil {
		return nil, fmt.Errorf("failed to create board: %w", err)
	}

	// Record the import
	miroName := "Miro Export"
	imp := &models.MiroImport{
		ID:            uuid.New(),
		BoardID:       board.ID,
		UserID:        uid,
		Source:        "file",
		MiroBoardName: &miroName,
		ItemsTotal:    itemsCount,
		ItemsImported: itemsCount,
		Status:        "completed",
		CreatedAt:     time.Now(),
	}
	s.repo.MiroImport.Create(ctx, imp)

	return &models.MiroImportDTO{
		ID:            imp.ID,
		BoardID:       imp.BoardID,
		Source:        imp.Source,
		MiroBoardName: imp.MiroBoardName,
		ItemsTotal:    imp.ItemsTotal,
		ItemsImported: imp.ItemsImported,
		Status:        imp.Status,
		CreatedAt:     imp.CreatedAt,
	}, nil
}

// ImportMiroAPI imports a Miro board using the Miro API.
func (s *Service) ImportMiroAPI(ctx context.Context, userID, workspaceID string, req models.ImportMiroAPIRequest) (*models.MiroImportDTO, error) {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID")
	}
	wsid, err := uuid.Parse(workspaceID)
	if err != nil {
		return nil, fmt.Errorf("invalid workspace ID")
	}

	if !s.isWorkspaceEditorOrAbove(ctx, userID, wsid) {
		return nil, fmt.Errorf("editor access required")
	}

	// Fetch board data from Miro API
	miroData, err := s.FetchMiroBoard(ctx, req.AccessToken, req.MiroBoardID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch Miro board: %w", err)
	}

	// Convert to tldraw format
	tldrawData, itemsCount, err := ConvertMiroToTldraw(miroData)
	if err != nil {
		return nil, fmt.Errorf("failed to convert Miro data: %w", err)
	}

	// Extract board name
	var miroBoardInfo struct {
		Name string `json:"name"`
	}
	json.Unmarshal(miroData, &miroBoardInfo)
	boardName := miroBoardInfo.Name
	if boardName == "" {
		boardName = "Imported from Miro"
	}

	// Create the board
	board := &models.Board{
		ID:          uuid.New(),
		WorkspaceID: wsid,
		Title:       boardName,
		Data:        tldrawData,
		CreatedBy:   uid,
		UpdatedBy:   &uid,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.repo.Board.Create(ctx, board); err != nil {
		return nil, fmt.Errorf("failed to create board: %w", err)
	}

	// Record the import
	miroBoardID := req.MiroBoardID
	miroName := boardName
	imp := &models.MiroImport{
		ID:            uuid.New(),
		BoardID:       board.ID,
		UserID:        uid,
		Source:        "api",
		MiroBoardID:   &miroBoardID,
		MiroBoardName: &miroName,
		ItemsTotal:    itemsCount,
		ItemsImported: itemsCount,
		Status:        "completed",
		CreatedAt:     time.Now(),
	}
	s.repo.MiroImport.Create(ctx, imp)

	return &models.MiroImportDTO{
		ID:            imp.ID,
		BoardID:       imp.BoardID,
		Source:        imp.Source,
		MiroBoardID:   imp.MiroBoardID,
		MiroBoardName: imp.MiroBoardName,
		ItemsTotal:    imp.ItemsTotal,
		ItemsImported: imp.ItemsImported,
		Status:        imp.Status,
		CreatedAt:     imp.CreatedAt,
	}, nil
}

// GetMiroImportStatus returns the status of an import operation.
func (s *Service) GetMiroImportStatus(ctx context.Context, userID, importID string) (*models.MiroImportDTO, error) {
	iid, err := uuid.Parse(importID)
	if err != nil {
		return nil, fmt.Errorf("invalid import ID")
	}

	imp, err := s.repo.MiroImport.GetByID(ctx, iid)
	if err != nil {
		return nil, fmt.Errorf("import not found")
	}

	return &models.MiroImportDTO{
		ID:            imp.ID,
		BoardID:       imp.BoardID,
		Source:        imp.Source,
		MiroBoardID:   imp.MiroBoardID,
		MiroBoardName: imp.MiroBoardName,
		ItemsTotal:    imp.ItemsTotal,
		ItemsImported: imp.ItemsImported,
		Status:        imp.Status,
		Error:         imp.Error,
		CreatedAt:     imp.CreatedAt,
	}, nil
}
