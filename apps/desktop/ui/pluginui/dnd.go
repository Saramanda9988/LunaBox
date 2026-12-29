package pluginui

import (
	"strings"

	"github.com/egoist/mygo/ui"
)

type pluginDragPayload struct {
	instID   string
	dragType string
	data     any
}

type dragOverLocalState struct {
	over     bool
	dragType string
}

func eventMapID(events map[string]string, name string) string {
	if events == nil {
		return ""
	}
	return events[name]
}

func acceptsDrag(p map[string]any, instID string, payload pluginDragPayload) bool {
	if payload.instID != instID || payload.dragType == "" {
		return false
	}
	raw, exists := p["dropAccept"]
	if !exists || raw == nil {
		return true
	}
	switch v := raw.(type) {
	case string:
		return v == "*" || v == payload.dragType
	case []any:
		for _, item := range v {
			if s, ok := item.(string); ok && (s == "*" || s == payload.dragType) {
				return true
			}
		}
		return false
	case []string:
		for _, s := range v {
			if s == "*" || s == payload.dragType {
				return true
			}
		}
		return false
	default:
		return false
	}
}

// applyDragDrop 处理插件容器的外部文件拖放（DroppedFiles / FileDragOver）与窗口内拖拽（Drag / Drop / DragOver），
// 返回本帧是否处于外部文件拖经高亮或匹配的窗口内拖拽悬停高亮状态。
func (m *Manager) applyDragDrop(
	el ui.Element,
	p map[string]any,
	events map[string]string,
	inst *Instance,
	disabled bool,
) (fileDragActive, itemDragActive bool) {
	instID := ""
	if inst != nil {
		instID = inst.ID
	}

	dropFilesID := eventMapID(events, "dropFiles")
	fileDragOverID := eventMapID(events, "fileDragOver")
	hasFileDrop := dropFilesID != "" || fileDragOverID != "" || (p != nil && p["fileDragOver"] != nil)

	dropID := eventMapID(events, "drop")
	dragOverChangeID := eventMapID(events, "dragOverChange")
	hasItemDrop := dropID != "" || dragOverChangeID != "" || (p != nil && (p["dragOver"] != nil || p["dropAccept"] != nil))

	var hoveredPayload pluginDragPayload

	if !disabled {
		if raw, ok := p["dragData"].(map[string]any); ok {
			if dragType := propStr(raw, "type"); strings.TrimSpace(dragType) != "" {
				el.Drag(pluginDragPayload{
					instID:   instID,
					dragType: dragType,
					data:     raw["data"],
				})
			}
		}

		if hasFileDrop {
			if dropped := el.DroppedFiles(); len(dropped) > 0 && dropFilesID != "" {
				paths := append([]string(nil), dropped...)
				m.dispatch(inst, dropFilesID, paths)
			}
			fileDragActive = el.FileDragOver()
		}

		if hasItemDrop {
			if dropped, ok := ui.Drop[pluginDragPayload](el); ok && acceptsDrag(p, instID, dropped) && dropID != "" {
				m.dispatch(inst, dropID, map[string]any{
					"type": dropped.dragType,
					"data": dropped.data,
				})
			}
			if hovered, ok := ui.DragOver[pluginDragPayload](el); ok && acceptsDrag(p, instID, hovered) {
				itemDragActive = true
				hoveredPayload = hovered
			}
		}
	}

	if fileDragOverID != "" {
		wasOver := ui.Local(el, "dnd-file-over", func() bool { return false })
		if fileDragActive != *wasOver {
			*wasOver = fileDragActive
			m.dispatch(inst, fileDragOverID, fileDragActive)
		}
	}

	if dragOverChangeID != "" {
		st := ui.Local(el, "dnd-item-over", func() dragOverLocalState { return dragOverLocalState{} })
		if itemDragActive {
			if !st.over || st.dragType != hoveredPayload.dragType {
				st.over = true
				st.dragType = hoveredPayload.dragType
				ev := map[string]any{
					"over": true,
					"type": hoveredPayload.dragType,
				}
				if hoveredPayload.data != nil {
					ev["data"] = hoveredPayload.data
				}
				m.dispatch(inst, dragOverChangeID, ev)
			}
		} else if st.over {
			st.over = false
			st.dragType = ""
			m.dispatch(inst, dragOverChangeID, map[string]any{
				"over": false,
			})
		}
	}

	return fileDragActive, itemDragActive
}
