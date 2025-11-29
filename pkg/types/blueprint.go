package types

// Blueprint represents a DevFlow configuration blueprint
type Blueprint struct {
	Name        string            `yaml:"name"`
	Version     string            `yaml:"version"`
	Description string            `yaml:"description"`
	Stack       string            `yaml:"stack"`
	Requires    Requirements      `yaml:"requires"`
	Context     Context           `yaml:"context"`
	Skills      []Skill           `yaml:"skills"`
	MCP         []MCPServer       `yaml:"mcp,omitempty"`
	Settings    map[string]interface{} `yaml:"settings,omitempty"`
}

// Requirements specifies tool version requirements
type Requirements struct {
	ClaudeCLI string `yaml:"claude-cli,omitempty"`
	Cursor    string `yaml:"cursor,omitempty"`
	Copilot   string `yaml:"copilot,omitempty"`
}

// Context defines the AI context configuration
type Context struct {
	CodingStandards   string   `yaml:"coding_standards"`
	ProjectStructure  string   `yaml:"project_structure,omitempty"`
	Behavioral        string   `yaml:"behavioral,omitempty"`
	AdditionalContext []string `yaml:"additional_context,omitempty"`
}

// Skill represents a custom AI skill
type Skill struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
	Instructions string `yaml:"instructions"`
	Script      string `yaml:"script,omitempty"`
}

// MCPServer represents an MCP server configuration
type MCPServer struct {
	Name    string                 `yaml:"name"`
	Command string                 `yaml:"command"`
	Args    []string               `yaml:"args,omitempty"`
	Env     map[string]string      `yaml:"env,omitempty"`
	Config  map[string]interface{} `yaml:"config,omitempty"`
}

// Manifest tracks installed DevFlow configuration
type Manifest struct {
	BlueprintName    string            `json:"blueprint_name"`
	BlueprintVersion string            `json:"blueprint_version"`
	InstalledAt      string            `json:"installed_at"`
	UpdatedAt        string            `json:"updated_at"`
	Customizations   []string          `json:"customizations,omitempty"`
	Metadata         map[string]string `json:"metadata,omitempty"`
}

// ClaudeSettings represents .claude/settings.json structure
type ClaudeSettings struct {
	MCPServers map[string]MCPServerConfig `json:"mcpServers,omitempty"`
	Memory     *MemoryConfig              `json:"memory,omitempty"`
	Shell      *ShellConfig               `json:"shell,omitempty"`
}

// MCPServerConfig is the format for MCP server in settings.json
type MCPServerConfig struct {
	Command string            `json:"command"`
	Args    []string          `json:"args,omitempty"`
	Env     map[string]string `json:"env,omitempty"`
}

// MemoryConfig represents memory settings
type MemoryConfig struct {
	Enabled bool `json:"enabled"`
}

// ShellConfig represents shell settings
type ShellConfig struct {
	AllowedCommands []string `json:"allowedCommands,omitempty"`
}
