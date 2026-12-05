package ink

import (
	"encoding/json"
	"fmt"
	"strings"
)

// JTokenToRuntimeObject converts a JSON token (any) into a RuntimeObject.
func JTokenToRuntimeObject(token any) (RuntimeObject, error) {
	switch v := token.(type) {
	case json.Number:
		// A number written with a decimal point or an exponent is a float, even
		// if it is whole ("4.0"); anything else is an int. This needs the JSON to
		// be decoded with json.Decoder.UseNumber, as NewStory does.
		if strings.ContainsAny(v.String(), ".eE") {
			f, err := v.Float64()
			if err != nil {
				return nil, fmt.Errorf("invalid number %q: %w", v.String(), err)
			}
			return NewFloatValue(f), nil
		}
		i, err := v.Int64()
		if err != nil {
			return nil, fmt.Errorf("invalid number %q: %w", v.String(), err)
		}
		return NewIntValue(wrapInt32(int(i))), nil
	case float64:
		// Only seen when the caller decoded the JSON without UseNumber, in which
		// case "4.0" and "4" can no longer be told apart.
		if v == float64(int(v)) {
			return NewIntValue(int(v)), nil
		}
		return NewFloatValue(v), nil
	case int:
		return NewIntValue(v), nil
	case bool:
		return NewBoolValue(v), nil
	case string:
		return jStringToRuntimeObject(v)

	case []any:
		return JArrayToContainer(v)

	case map[string]any:
		// Handle maps (diverts, choices, etc.)
		return JMapToRuntimeObject(v)

	case nil:
		return nil, nil
	}

	return nil, fmt.Errorf("failed to convert token to runtime object: %v (type %T)", token, token)
}

// JArrayToContainer converts a JSON array to a Container.
func JArrayToContainer(jArray []any) (*Container, error) {
	container := NewContainer()

	// 1. Parse content (all but last element)
	contentCount := len(jArray)
	if contentCount > 0 {
		lastEl := jArray[contentCount-1]
		// Check if last element is metadata
		if _, ok := lastEl.(map[string]any); ok || lastEl == nil {
			contentCount--
		}
	}

	for i := 0; i < contentCount; i++ {
		v := jArray[i]
		obj, err := JTokenToRuntimeObject(v)
		if err != nil {
			return nil, fmt.Errorf("failed to parse content at index %d: %w", i, err)
		}
		if obj != nil {
			if err := container.AddContent(obj); err != nil {
				return nil, err
			}
		}
	}

	// 2. Parse metadata from the last element if it exists
	if len(jArray) > 0 {
		lastEl := jArray[len(jArray)-1]
		if md, ok := lastEl.(map[string]any); ok {
			if err := parseContainerMetadata(container, md); err != nil {
				return nil, err
			}
		}
	}

	return container, nil
}

// JMapToRuntimeObject converts a JSON map to a runtime object.
func JMapToRuntimeObject(jMap map[string]any) (RuntimeObject, error) {
	if obj, ok := parseVariableOperation(jMap); ok {
		return obj, nil
	}

	if obj, ok := parseDivert(jMap); ok {
		return obj, nil
	}

	if obj, ok := parseList(jMap); ok {
		return obj, nil
	}

	if obj, ok := parseDivertTargetValue(jMap); ok {
		return obj, nil
	}

	if obj, ok := parseChoicePoint(jMap); ok {
		return obj, nil
	}

	return nil, fmt.Errorf("map tokens not fully implemented yet: %v", jMap)
}

// JObjectToRuntime converts a JSON object to a runtime container.
func JObjectToRuntime(root map[string]any) (*Container, error) {
	rootToken, ok := root["root"]
	if !ok {
		return nil, fmt.Errorf("root object not found in json")
	}

	rootList, ok := rootToken.([]any)
	if !ok {
		return nil, fmt.Errorf("root is not a list")
	}

	return JArrayToContainer(rootList)
}

func jStringToRuntimeObject(v string) (RuntimeObject, error) {
	if strings.HasPrefix(v, "^") {
		return NewStringValue(v[1:]), nil
	}
	if v == "\n" {
		return NewStringValue("\n"), nil
	}
	if v == "<>" {
		return NewGlue(), nil
	}

	if obj, ok := parseDivertShorthand(v); ok {
		return obj, nil
	}

	if obj, ok := parseControlCommand(v); ok {
		return obj, nil
	}

	if v == "L^" {
		v = "^"
	}

	// Native functions
	if NativeFunctionCallExists(v) {
		return NewNativeFunctionCall(v), nil
	}

	return nil, fmt.Errorf("unknown token type: string %v", v)
}

func parseDivertShorthand(v string) (RuntimeObject, bool) {
	// Divert shorthand (from test cases)
	if strings.HasPrefix(v, "-> ") {
		target := strings.TrimPrefix(v, "-> ")
		if !strings.HasPrefix(target, ".") {
			target = ".^." + target
		}
		div := NewDivert()
		div.TargetPath = NewPathFromString(target)
		return div, true
	}

	if strings.HasPrefix(v, "->t-> ") {
		target := strings.TrimPrefix(v, "->t-> ")
		if !strings.HasPrefix(target, ".") {
			target = ".^." + target
		}
		div := NewDivertWithPushType(PushPopTypeTunnel)
		div.TargetPath = NewPathFromString(target)
		return div, true
	}
	return nil, false
}

func parseControlCommand(v string) (RuntimeObject, bool) {
	if v == VoidName {
		return NewVoid(), true
	}
	if cmd, ok := controlCommandTokens[v]; ok {
		return NewControlCommand(cmd), true
	}
	return nil, false
}

// controlCommandTokens maps the tokens used in compiled ink JSON to commands.
var controlCommandTokens = map[string]CommandType{
	"ev":              CommandTypeEvalStart,
	"out":             CommandTypeEvalOutput,
	"/ev":             CommandTypeEvalEnd,
	"du":              CommandTypeDuplicate,
	"pop":             CommandTypePopEvaluatedValue,
	"~ret":            CommandTypePopFunction,
	"->->":            CommandTypePopTunnel,
	"str":             CommandTypeBeginString,
	"/str":            CommandTypeEndString,
	noOpCommandString: CommandTypeNoOp,
	"choiceCnt":       CommandTypeChoiceCount,
	"turn":            CommandTypeTurns,
	"turns":           CommandTypeTurnsSince,
	"readc":           CommandTypeReadCount,
	"rnd":             CommandTypeRandom,
	"srnd":            CommandTypeSeedRandom,
	"visit":           CommandTypeVisitIndex,
	"seq":             CommandTypeSequenceShuffleIndex,
	"thread":          CommandTypeStartThread,
	"done":            CommandTypeDone,
	"end":             CommandTypeEnd,
	"listInt":         CommandTypeListFromInt,
	"range":           CommandTypeListRange,
	"lrnd":            CommandTypeListRandom,
	"#":               CommandTypeBeginTag,
	"/#":              CommandTypeEndTag,
}

func parseContainerMetadata(container *Container, md map[string]any) error {
	for k, v := range md {
		if k == "#n" {
			if name, ok := v.(string); ok {
				container.SetName(name)
			}
			continue
		}
		if k == "#f" {
			parseContainerFlags(container, v)
			continue
		}
		if k == "flg" || k == "listDefs" {
			continue
		}

		if err := parseNamedContent(container, k, v); err != nil {
			return err
		}
	}
	return nil
}

func parseVariableOperation(jMap map[string]any) (RuntimeObject, bool) {
	if v, ok := jMap["VAR?"].(string); ok {
		return NewVariableReference(v), true
	}
	if v, ok := jMap["CNT?"].(string); ok {
		// A read count: a reference to how often a container has been visited
		readCount := NewVariableReference("")
		readCount.PathForCount = NewPathFromString(v)
		return readCount, true
	}
	if v, ok := jMap["^var"].(string); ok {
		// A variable pointer, as passed to a "ref" parameter
		contextIndex := -1
		if ci, ok := jsonInt(jMap["ci"]); ok {
			contextIndex = ci
		}
		return NewVariablePointerValue(v, contextIndex), true
	}
	if v, ok := jMap["#"].(string); ok {
		// Legacy tag, from stories compiled before tags could be dynamic
		return NewTag(v), true
	}

	_, isReassignment := jMap["re"]
	if v, ok := jMap["VAR="].(string); ok {
		va := NewVariableAssignment(v, !isReassignment)
		va.isGlobal = true
		return va, true
	}
	if v, ok := jMap["temp="].(string); ok {
		va := NewVariableAssignment(v, !isReassignment)
		va.isGlobal = false
		return va, true
	}
	return nil, false
}

// jsonInt reads an integer from a decoded JSON number.
func jsonInt(v any) (int, bool) {
	switch n := v.(type) {
	case json.Number:
		if i, err := n.Int64(); err == nil {
			return int(i), true
		}
		if f, err := n.Float64(); err == nil {
			return int(f), true
		}
	case float64:
		return int(n), true
	case int:
		return n, true
	}
	return 0, false
}

func parseDivert(jMap map[string]any) (RuntimeObject, bool) {
	var div *Divert
	var target any
	if v, ok := jMap["->"]; ok {
		div, target = NewDivert(), v
	} else if v, ok := jMap["f()"]; ok {
		div, target = NewDivertWithPushType(PushPopTypeFunction), v
	} else if v, ok := jMap["->t->"]; ok {
		div, target = NewDivertWithPushType(PushPopTypeTunnel), v
	} else if v, ok := jMap["x()"]; ok {
		div, target = NewDivert(), v
		div.IsExternal = true
	} else {
		return nil, false
	}

	targetStr, ok := target.(string)
	if !ok {
		return nil, false
	}

	if _, isVariable := jMap["var"]; isVariable {
		div.VariableDivertName = targetStr
	} else {
		div.TargetPath = NewPathFromString(targetStr)
	}

	_, div.IsConditional = jMap["c"]

	if div.IsExternal {
		if args, ok := jsonInt(jMap["exArgs"]); ok {
			div.ExternalArgs = args
		}
	}
	return div, true
}

// parseListOriginNames reads the "origins" of a list: the names of the list
// definitions that it belongs to, which the compiler writes for a list that
// has no items to tell. It returns nil if there are none.
func parseListOriginNames(jMap map[string]any) []string {
	origins, ok := jMap["origins"].([]any)
	if !ok {
		return nil
	}
	names := make([]string, 0, len(origins))
	for _, origin := range origins {
		if name, ok := origin.(string); ok {
			names = append(names, name)
		}
	}
	return names
}

func parseList(jMap map[string]any) (RuntimeObject, bool) {
	if v, ok := jMap["list"]; ok {
		if listMap, ok := v.(map[string]any); ok {
			inkList := NewList()
			for rawName, val := range listMap {
				var originName string
				var itemName string
				parts := strings.Split(rawName, ".")
				if len(parts) == 2 {
					originName = parts[0]
					itemName = parts[1]
				} else {
					itemName = rawName
				}
				var itemVal int
				if i, ok := jsonInt(val); ok {
					itemVal = i
				} else if s, ok := val.(string); ok {
					originName = rawName
					itemName = s
					itemVal = 1
				}
				inkList.Add(NewListItem(originName, itemName), itemVal)
			}
			inkList.SetInitialOriginNames(parseListOriginNames(jMap))
			return NewListValue(inkList), true
		}
	}
	return nil, false
}

func parseChoicePoint(jMap map[string]any) (RuntimeObject, bool) {
	if v, ok := jMap["*"]; ok {
		pathString := v.(string)
		cp := NewChoicePoint(false, false, false, false, false)
		cp.SetPathStringOnChoice(pathString)
		if flg, ok := jsonInt(jMap["flg"]); ok {
			cp.SetFlags(flg)
		}
		return cp, true
	}
	if v, ok := jMap["+"]; ok {
		pathString := v.(string)
		cp := NewChoicePoint(false, false, false, false, false)
		cp.SetPathStringOnChoice(pathString)
		if flg, ok := jsonInt(jMap["flg"]); ok {
			cp.SetFlags(flg)
		}
		return cp, true
	}
	return nil, false
}

func parseDivertTargetValue(jMap map[string]any) (RuntimeObject, bool) {
	if v, ok := jMap["^->"]; ok {
		if targetStr, ok := v.(string); ok {
			return NewDivertTargetValue(NewPathFromString(targetStr)), true
		}
	}
	return nil, false
}

func parseContainerFlags(container *Container, v any) {
	if f, ok := jsonInt(v); ok {
		if (f & 1) > 0 {
			container.VisitsShouldBeCounted = true
		}
		if (f & 2) > 0 {
			container.TurnIndexShouldBeCounted = true
		}
		if (f & 4) > 0 {
			container.CountingAtStartOnly = true
		}
	}
}

func parseNamedContent(container *Container, k string, v any) error {
	childObj, err := JTokenToRuntimeObject(v)
	if err != nil {
		return fmt.Errorf("failed to parse named content '%s': %w", k, err)
	}

	if c, ok := childObj.(*Container); ok {
		c.SetName(k)
	}

	return container.AddNamedContent(k, childObj)
}
