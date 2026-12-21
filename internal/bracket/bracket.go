// Package bracket snapshots a git working tree before a tool call and,
// after it, names the code paths the call changed and can put them back
// (#1467, #1468). It writes to a store of its own: an index and an object
// dir apart from the agent's, so the repo's index and objects stay as they
// are. What is code and whether a change stays is its caller's to say.
package bracket
