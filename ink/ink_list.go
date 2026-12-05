package ink

import (
	"math"
	"sort"
	"strings"
)

// ListItem represents an item in an ink list.
type ListItem struct {
	OriginName string
	ItemName   string
}

// FullName returns the full name of the item.
func (i ListItem) FullName() string {
	if i.OriginName == "" {
		return i.ItemName
	}
	return i.OriginName + "." + i.ItemName
}

// String returns the string representation of the item.
func (i ListItem) String() string {
	return i.FullName()
}

// NewListItem creates a new ListItem.
func NewListItem(originName, itemName string) ListItem {
	return ListItem{
		OriginName: originName,
		ItemName:   itemName,
	}
}

// List represents a list value in Ink.
// It maps ListItem to int (value).
// Note: In C#, currently supported underlying type is int.
type List struct {
	Items map[ListItem]int
	// Origins of the list items (definitions). The story fills this in from
	// OriginNames when the list is used in an expression.
	Origins []*ListDefinition
	// originNames is what the list knows about where it came from when it has
	// no items to tell. See OriginNames.
	originNames []string
}

// OriginNames returns the names of the list definitions that this list
// belongs to. They come from the list's items; an empty list has none, so it
// reports the names it was given when it was created or assigned to a
// variable that held a list before. That is what lets LIST_ALL and
// LIST_INVERT work on an empty list.
func (il *List) OriginNames() []string {
	if len(il.Items) > 0 {
		seen := make(map[string]bool)
		names := make([]string, 0, 1)
		for _, entry := range il.orderedItems() {
			if name := entry.Item.OriginName; !seen[name] {
				seen[name] = true
				names = append(names, name)
			}
		}
		il.originNames = names
	}
	return il.originNames
}

// SetInitialOriginNames tells the list which list definitions it belongs to,
// for as long as it has no items.
func (il *List) SetInitialOriginNames(names []string) {
	if names == nil {
		il.originNames = nil
		return
	}
	il.originNames = append([]string(nil), names...)
}

// retainListOriginsForAssignment keeps the origins of a list variable when
// the empty list is assigned to it.
func retainListOriginsForAssignment(oldValue, newValue RuntimeObject) {
	oldList, oldOK := oldValue.(*ListValue)
	newList, newOK := newValue.(*ListValue)
	if oldOK && newOK && newList.Value.Count() == 0 {
		newList.Value.SetInitialOriginNames(oldList.Value.OriginNames())
	}
}

// NewList creates a new empty List.
func NewList() *List {
	return &List{
		Items:   make(map[ListItem]int),
		Origins: make([]*ListDefinition, 0),
	}
}

// Add adds an item to the list.
func (il *List) Add(item ListItem, value int) {
	il.Items[item] = value
}

// Contains checks if the list contains an item.
func (il *List) Contains(item ListItem) bool {
	_, ok := il.Items[item]
	return ok
}

// Remove removes an item from the list.
func (il *List) Remove(item ListItem) {
	delete(il.Items, item)
}

// Union returns a new List containing items from both lists.
func (il *List) Union(other *List) *List {
	newItems := make(map[ListItem]int)
	for k, v := range il.Items {
		newItems[k] = v
	}
	for k, v := range other.Items {
		newItems[k] = v
	}

	// Merge origins
	newOrigins := make([]*ListDefinition, 0, len(il.Origins)+len(other.Origins))
	newOrigins = append(newOrigins, il.Origins...)
	for _, o := range other.Origins {
		found := false
		for _, existing := range newOrigins {
			if existing == o {
				found = true
				break
			}
		}
		if !found {
			newOrigins = append(newOrigins, o)
		}
	}

	return &List{Items: newItems, Origins: newOrigins, originNames: append([]string(nil), il.originNames...)}
}

// Subtract returns a new List with items from the second list removed from the first.
func (il *List) Subtract(other *List) *List {
	newItems := make(map[ListItem]int)
	for k, v := range il.Items {
		if !other.Contains(k) {
			newItems[k] = v
		}
	}

	// Keep origins from the first list (base)
	// Usually subtraction keeps the "type" of the original list.
	newOrigins := make([]*ListDefinition, len(il.Origins))
	copy(newOrigins, il.Origins)

	return &List{Items: newItems, Origins: newOrigins, originNames: append([]string(nil), il.originNames...)}
}

// Intersect returns a new List with items present in both lists.
func (il *List) Intersect(other *List) *List {
	newItems := make(map[ListItem]int)
	for k, v := range il.Items {
		if other.Contains(k) {
			newItems[k] = v
		}
	}
	return &List{Items: newItems, Origins: make([]*ListDefinition, 0)}
}

// Has returns true if this list contains all items from the other list.
func (il *List) Has(other *List) bool {
	for k := range other.Items {
		if !il.Contains(k) {
			return false
		}
	}
	return true
}

// -- Value Implementation for ListValue --

// ListValue wraps an List as a Runtime Value.
type ListValue struct {
	value[*List]
}

// NewListValue creates a new ListValue.
func NewListValue(list *List) *ListValue {
	lv := &ListValue{}
	lv.Value = list
	return lv
}

// GetValueType returns the type of the value.
func (lv *ListValue) GetValueType() ValueType {
	return ValueTypeList
}

// IsTruthy returns true if the list is not empty.
func (lv *ListValue) IsTruthy() bool {
	return len(lv.Value.Items) > 0
}

// Cast converts the value to a new type, using the highest item in the list:
// its value for a number, its full name for a string.
func (lv *ListValue) Cast(newType ValueType) (Value, error) {
	maxItem, maxValue := lv.Value.MaxItem()
	switch newType {
	case ValueTypeList:
		return lv, nil
	case ValueTypeInt:
		if maxItem.IsNull() {
			return NewIntValue(0), nil
		}
		return NewIntValue(maxValue), nil
	case ValueTypeFloat:
		if maxItem.IsNull() {
			return NewFloatValue(0), nil
		}
		return NewFloatValue(float64(maxValue)), nil
	case ValueTypeString:
		if maxItem.IsNull() {
			return NewStringValue(""), nil
		}
		return NewStringValue(maxItem.String()), nil
	}
	return nil, badCast(lv, newType)
}

// String returns the names of the items in the list, in value order, as the
// story prints a list.
func (lv *ListValue) String() string {
	return lv.Value.String()
}

// IsNull reports whether the item is the zero value, i.e. no item at all.
func (i ListItem) IsNull() bool {
	return i.OriginName == "" && i.ItemName == ""
}

// listEntry is an item of a list together with its value.
type listEntry struct {
	Item  ListItem
	Value int
}

// orderedItems returns the items sorted by value, then by origin and name so
// that the order is stable.
func (il *List) orderedItems() []listEntry {
	ordered := make([]listEntry, 0, len(il.Items))
	for item, value := range il.Items {
		ordered = append(ordered, listEntry{Item: item, Value: value})
	}
	sort.Slice(ordered, func(i, j int) bool {
		a, b := ordered[i], ordered[j]
		if a.Value != b.Value {
			return a.Value < b.Value
		}
		if a.Item.OriginName != b.Item.OriginName {
			return a.Item.OriginName < b.Item.OriginName
		}
		return a.Item.ItemName < b.Item.ItemName
	})
	return ordered
}

// String returns the names of the items in the list in value order,
// separated by ", ".
func (il *List) String() string {
	ordered := il.orderedItems()
	names := make([]string, len(ordered))
	for i, entry := range ordered {
		names[i] = entry.Item.ItemName
	}
	return strings.Join(names, ", ")
}

// Count returns the number of items in the list.
func (il *List) Count() int {
	return len(il.Items)
}

// MaxItem returns the item with the highest value and that value. For an
// empty list it returns the null item and 0.
func (il *List) MaxItem() (ListItem, int) {
	ordered := il.orderedItems()
	if len(ordered) == 0 {
		return ListItem{}, 0
	}
	// The first of several items that share the highest value
	best := ordered[len(ordered)-1]
	for i := len(ordered) - 2; i >= 0 && ordered[i].Value == best.Value; i-- {
		best = ordered[i]
	}
	return best.Item, best.Value
}

// MinItem returns the item with the lowest value and that value. For an
// empty list it returns the null item and 0.
func (il *List) MinItem() (ListItem, int) {
	ordered := il.orderedItems()
	if len(ordered) == 0 {
		return ListItem{}, 0
	}
	return ordered[0].Item, ordered[0].Value
}

// MaxAsList returns a list that holds only the highest item.
func (il *List) MaxAsList() *List {
	result := NewList()
	if il.Count() > 0 {
		result.Add(il.MaxItem())
	}
	return result
}

// MinAsList returns a list that holds only the lowest item.
func (il *List) MinAsList() *List {
	result := NewList()
	if il.Count() > 0 {
		result.Add(il.MinItem())
	}
	return result
}

// OriginOfMaxItem returns the definition that the highest item belongs to,
// or nil if the list doesn't know its origins.
func (il *List) OriginOfMaxItem() *ListDefinition {
	maxItem, _ := il.MaxItem()
	for _, origin := range il.Origins {
		if origin.Name == maxItem.OriginName {
			return origin
		}
	}
	return nil
}

// ContainsList reports whether every item of other is in this list. It is
// the ink "?" operator: false if either list is empty.
func (il *List) ContainsList(other *List) bool {
	if other.Count() == 0 || il.Count() == 0 {
		return false
	}
	return il.Has(other)
}

// Equals reports whether both lists hold exactly the same items.
func (il *List) Equals(other *List) bool {
	if other == nil || other.Count() != il.Count() {
		return false
	}
	return il.Has(other)
}

// GreaterThan reports whether every item in this list is greater than every
// item in other.
func (il *List) GreaterThan(other *List) bool {
	if il.Count() == 0 {
		return false
	}
	if other.Count() == 0 {
		return true
	}
	_, minValue := il.MinItem()
	_, otherMax := other.MaxItem()
	return minValue > otherMax
}

// GreaterThanOrEquals reports whether the lowest and highest items of this
// list are at least those of other.
func (il *List) GreaterThanOrEquals(other *List) bool {
	if il.Count() == 0 {
		return false
	}
	if other.Count() == 0 {
		return true
	}
	_, minValue := il.MinItem()
	_, maxValue := il.MaxItem()
	_, otherMin := other.MinItem()
	_, otherMax := other.MaxItem()
	return minValue >= otherMin && maxValue >= otherMax
}

// LessThan reports whether every item in this list is less than every item
// in other.
func (il *List) LessThan(other *List) bool {
	if other.Count() == 0 {
		return false
	}
	if il.Count() == 0 {
		return true
	}
	_, maxValue := il.MaxItem()
	_, otherMin := other.MinItem()
	return maxValue < otherMin
}

// LessThanOrEquals reports whether the lowest and highest items of this list
// are at most those of other.
func (il *List) LessThanOrEquals(other *List) bool {
	if other.Count() == 0 {
		return false
	}
	if il.Count() == 0 {
		return true
	}
	_, minValue := il.MinItem()
	_, maxValue := il.MaxItem()
	_, otherMin := other.MinItem()
	_, otherMax := other.MaxItem()
	return maxValue <= otherMax && minValue <= otherMin
}

// All returns a list of every item from the definitions that this list
// originates from (LIST_ALL).
func (il *List) All() *List {
	result := NewList()
	for _, origin := range il.Origins {
		for name, value := range origin.Items {
			result.Add(NewListItem(origin.Name, name), value)
		}
	}
	return result
}

// Inverse returns the items from this list's origins that are not in the
// list (LIST_INVERT).
func (il *List) Inverse() *List {
	result := NewList()
	for _, origin := range il.Origins {
		for name, value := range origin.Items {
			item := NewListItem(origin.Name, name)
			if !il.Contains(item) {
				result.Add(item, value)
			}
		}
	}
	return result
}

// ListWithSubRange returns the items whose values lie between two bounds,
// inclusive. Each bound is either an int or a *List, whose lowest (for the
// minimum) or highest (for the maximum) item is used.
func (il *List) ListWithSubRange(minBound, maxBound any) *List {
	result := NewList()
	if il.Count() == 0 {
		return result
	}

	minValue, maxValue := 0, math.MaxInt32
	switch bound := minBound.(type) {
	case int:
		minValue = bound
	case *List:
		if bound.Count() > 0 {
			_, minValue = bound.MinItem()
		}
	}
	switch bound := maxBound.(type) {
	case int:
		maxValue = bound
	case *List:
		if bound.Count() > 0 {
			_, maxValue = bound.MaxItem()
		}
	}

	result.SetInitialOriginNames(il.OriginNames())
	result.Origins = append(result.Origins, il.Origins...)
	for _, entry := range il.orderedItems() {
		if entry.Value >= minValue && entry.Value <= maxValue {
			result.Add(entry.Item, entry.Value)
		}
	}
	return result
}
