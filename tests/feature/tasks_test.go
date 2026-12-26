package feature_test

import (
	"fmt"
	"strings"
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestTasksAreListed(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Task)
	client.Create(factories.Task)

	client.GetJSON("/api/tasks").AssertOK().AssertJSONCount("data", 2)
}

func TestATaskCanBeCreated(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/tasks", map[string]any{"title": "Learn Laravel Go"}).
		AssertCreated().
		AssertJSONPath("title", "Learn Laravel Go").
		AssertJSONPath("completed", false)

	client.GetJSON("/api/tasks").AssertJSONCount("data", 1)
}

func TestATitleIsRequired(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/tasks", map[string]any{}).AssertInvalid("title")
}

func TestATitleHasAMaximumLength(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/tasks", map[string]any{"title": strings.Repeat("a", 256)}).AssertInvalid("title")
}

func TestATaskCanBeShown(t *testing.T) {
	client := tests.New(t)
	task := client.Create(factories.Task)

	client.GetJSON(fmt.Sprintf("/api/tasks/%d", task.ID)).AssertOK().AssertJSONPath("title", task.Title)
}

func TestAMissingTaskIsNotFound(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/tasks/999").AssertNotFound()
}

func TestAnUpdateOnlyChangesTheFieldsSent(t *testing.T) {
	client := tests.New(t)
	task := client.Create(factories.Task)
	url := fmt.Sprintf("/api/tasks/%d", task.ID)

	client.PatchJSON(url, map[string]any{"completed": true}).
		AssertOK().
		AssertJSONPath("completed", true).
		AssertJSONPath("title", task.Title).
		AssertJSONPath("description", *task.Description)

	client.PatchJSON(url, map[string]any{"completed": false, "description": nil}).
		AssertOK().
		AssertJSONPath("completed", false).
		AssertJSONPath("description", nil)
}

func TestAnUpdateCannotClearTheTitle(t *testing.T) {
	client := tests.New(t)
	task := client.Create(factories.Task)

	client.PatchJSON(fmt.Sprintf("/api/tasks/%d", task.ID), map[string]any{"title": ""}).AssertInvalid("title")
}

func TestATaskCanBeDeleted(t *testing.T) {
	client := tests.New(t)
	task := client.Create(factories.Task)
	url := fmt.Sprintf("/api/tasks/%d", task.ID)

	client.Delete(url).AssertNoContent()
	client.GetJSON(url).AssertNotFound()
}
