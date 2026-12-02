package arg

import "unicode/utf8"

// Options base definition.
type Options struct {
	short      map[string]*Option
	long       map[string]*Option
	positional []*Option
	posmap     map[string]*Option
	groups     map[string]*Group
	commands   map[string]*Command
	// Order of groups.
	order []string
	// Args contains args not parsed as options, commands or positional args.
	Args []string
	// CommandRun is set to the command name when a subcommand is dispatched by Parse.
	CommandRun string

	appname string
	// appdesc is a short one-line description shown in help output.
	appdesc string
	// hashelp is true if default help is defined.
	hashelp bool
}

// New options instance.
// name - Name of the program.
// desc - Short one-line description of the program shown in help.
func New(name, desc string) *Options {
	opt := &Options{
		short:    make(map[string]*Option),
		long:     make(map[string]*Option),
		posmap:   make(map[string]*Option),
		groups:   make(map[string]*Group),
		commands: make(map[string]*Command),
		appname:  name,
		appdesc:  desc,
	}

	opt.AddGroup(GroupDefault)
	return opt
}

// GroupCount returns the number of groups.
func (opt *Options) GroupCount() int {
	return len(opt.order)
}

// AddGroup adds a new group. This ensures the order for help listing.
func (opt *Options) AddGroup(group string) *Group {
	if _, ok := opt.groups[group]; ok {
		return opt.groups[group]
	}
	opt.groups[group] = &Group{Name: group}
	opt.order = append(opt.order, group)
	return opt.groups[group]
}

// GetGroup returns a pointer to a group.
func (opt *Options) GetGroup(name string) *Group {
	if name == "" {
		return opt.groups[GroupDefault]
	}

	g := opt.groups[name]
	return g
}

// GetGroups returns a slice of groups.
func (opt *Options) GetGroups() []*Group {
	list := [](*Group){}
	for _, g := range opt.order {
		list = append(list, opt.groups[g])
	}
	return list
}

// RemoveGroup from map and order.
func (opt *Options) RemoveGroup(name string) {
	delete(opt.groups, name)
	for i, v := range opt.order {
		if v == name {
			opt.order = append(opt.order[:i], opt.order[i+1:]...)
			return
		}
	}
}

// GetOption returns a pointer to an option.
func (opt *Options) GetOption(name string) *Option {
	var o *Option
	var ok bool
	if utf8.RuneCountInString(name) > 1 {
		o, ok = opt.long[name]
	} else {
		o, ok = opt.short[name]
	}

	if !ok {
		return nil
	}

	return o
}

// GetBool returns a bool option's value.
func (opt *Options) GetBool(name string) bool {
	o := opt.GetOption(name)
	if o == nil {
		return false
	}

	if o.Value == nil {
		if o.Default != nil {
			if v, ok := o.Default.(bool); ok {
				return v
			}
		}

		return false
	}

	if v, ok := o.Value.(bool); ok {
		return v
	}
	return false
}

// GetString returns a string option's value.
func (opt *Options) GetString(name string) string {
	o := opt.GetOption(name)
	if o == nil {
		return ""
	}

	if o.Value == nil {
		if o.Default != nil {
			if v, ok := o.Default.(string); ok {
				return v
			}
		}

		return ""
	}

	if v, ok := o.Value.(string); ok {
		return v
	}
	return ""
}

// GetStringSlice returns a string slice option's value.
func (opt *Options) GetStringSlice(name string) []string {
	o := opt.GetOption(name)
	if o == nil {
		return []string{}
	}

	if o.Value == nil {
		if o.Default != nil {
			if v, ok := o.Default.([]string); ok {
				return v
			}
		}

		return []string{}
	}

	if v, ok := o.Value.([]string); ok {
		return v
	}
	return []string{}
}

// GetInt returns an int option's value.
func (opt *Options) GetInt(name string) int {
	o := opt.GetOption(name)
	if o == nil {
		return 0
	}

	if o.Value == nil {
		if o.Default != nil {
			if v, ok := o.Default.(int); ok {
				return v
			}
		}

		return 0
	}

	if v, ok := o.Value.(int); ok {
		return v
	}
	return 0
}

// GetFloat returns a float option's value.
func (opt *Options) GetFloat(name string) float64 {
	o := opt.GetOption(name)
	if o == nil {
		return 0.0
	}

	if o.Value == nil {
		if o.Default != nil {
			if v, ok := o.Default.(float64); ok {
				return v
			}
		}

		return 0.0
	}

	if v, ok := o.Value.(float64); ok {
		return v
	}
	return 0.0
}
