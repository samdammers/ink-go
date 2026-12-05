package ink

import (
	"sort"
	"strings"
)

// ListDefinitionsOrigin stores definitions of lists.
type ListDefinitionsOrigin struct {
	Lists map[string]*ListDefinition
}

// NewListDefinitionsOrigin creates a new ListDefinitionsOrigin.
func NewListDefinitionsOrigin(lists []*ListDefinition) *ListDefinitionsOrigin {
	origin := &ListDefinitionsOrigin{
		Lists: make(map[string]*ListDefinition),
	}
	for _, l := range lists {
		origin.Lists[l.Name] = l
	}
	return origin
}

// FindSingleItemListWithName returns a list that holds the single item with
// the given name, which is either an item name on its own ("b") or a full
// name ("letters.b"). It returns nil if no list definition has such an item.
//
// If several lists define an item with the same name, the list whose name
// sorts first wins; ink source should use the full name in that case.
func (o *ListDefinitionsOrigin) FindSingleItemListWithName(name string) *ListValue {
	if strings.TrimSpace(name) == "" {
		return nil
	}

	originName, itemName, isFullName := strings.Cut(name, ".")
	if !isFullName {
		itemName = name
	}

	listNames := make([]string, 0, len(o.Lists))
	for listName := range o.Lists {
		listNames = append(listNames, listName)
	}
	sort.Strings(listNames)

	for _, listName := range listNames {
		if isFullName && listName != originName {
			continue
		}
		def := o.Lists[listName]
		if value, ok := def.ValueForItem(itemName); ok {
			list := NewList()
			list.Add(NewListItem(def.Name, itemName), value)
			list.Origins = append(list.Origins, def)
			return NewListValue(list)
		}
	}
	return nil
}
