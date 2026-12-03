package schema_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	schema "github.com/spatie/schema-org-go"
)

func requireDocument(t *testing.T, document schema.Document, want string) {
	t.Helper()
	data, err := schema.ToJSON(document)
	if err != nil {
		t.Fatal(err)
	}
	var gotValue, wantValue any
	if err := json.Unmarshal(data, &gotValue); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(want), &wantValue); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(gotValue, wantValue) {
		t.Fatalf("got %s\nwant %s", data, want)
	}
}

func TestPropertiesAndLiveNesting(t *testing.T) {
	child := schema.ContactPoint().AreaServed("Worldwide")
	address, _ := url.Parse("https://spatie.be")
	stamp := time.Date(2026, 12, 2, 23, 4, 5, 987, time.FixedZone("Brussels", 3600))
	business := schema.LocalBusiness().Name("Spatie").Email("info@spatie.be").
		ContactPoint([]*schema.Entity{child}).
		AddProperties(map[string]any{"active": false, "count": 0, "empty": []string{}, "dateCreated": stamp,
			"url": address, "object": map[string]any{"child": child}, "nil": nil})
	business.Name("").Name(nil).When(true, func(e *schema.Entity) { e.SetProperty("foo", "bar") }).
		When(false, func(e *schema.Entity) { e.Name("wrong") })
	child.Email("later@example.com")
	if business.GetProperty("missing", "fallback") != "fallback" || business.GetProperty("missing") != nil {
		t.Fatal("default property value")
	}
	properties := business.GetProperties()
	properties["name"] = "wrong"
	if !business.HasProperty("name") || business.GetProperty("name") != "Spatie" {
		t.Fatal("properties map was not copied")
	}
	business.RemoveProperty("foo")
	if business.HasProperty("foo") {
		t.Fatal("property was not removed")
	}
	requireDocument(t, business, `{
		"@context":"https://schema.org","@type":"LocalBusiness","name":"Spatie","email":"info@spatie.be",
		"active":false,"count":0,"empty":[],"dateCreated":"2026-12-02T23:04:05+01:00","url":"https://spatie.be",
		"contactPoint":[{"@type":"ContactPoint","areaServed":"Worldwide","email":"later@example.com"}],
		"object":{"child":{"@type":"ContactPoint","areaServed":"Worldwide","email":"later@example.com"}}
	}`)
	encoded, err := json.Marshal(business)
	if err != nil || !strings.Contains(string(encoded), `"@type":"LocalBusiness"`) {
		t.Fatalf("json.Marshal: %s %v", encoded, err)
	}
	large, err := schema.Thing().SetProperty("raw", json.RawMessage(`{"n":9007199254740993}`)).ToJSON()
	if err != nil || !strings.Contains(string(large), `9007199254740993`) {
		t.Fatalf("custom JSON lost numeric precision: %s %v", large, err)
	}
	number, err := schema.Thing().SetProperty("number", json.Number("9007199254740993")).ToJSON()
	if err != nil || !strings.Contains(string(number), `"number":9007199254740993`) {
		t.Fatalf("JSON number was encoded as a string: %s %v", number, err)
	}
}

func TestIdentifiersAndReferences(t *testing.T) {
	a, b := schema.Person().Name("A"), schema.Person().Name("B")
	a.SetProperty("partner", b.Referenced())
	b.SetProperty("partner", a.Referenced())
	a.Identifier("#a").SetProperty("@id", "wrong")
	b.Identifier("#b")
	for range 2 {
		requireDocument(t, a, `{"@context":"https://schema.org","@type":"Person","@id":"#a","name":"A","partner":{"@id":"#b"}}`)
	}
	b.Identifier("#changed")
	requireDocument(t, a.Referenced(), `{"@id":"#a"}`)
	value, err := a.ToArray()
	if err != nil || value["partner"].(map[string]any)["@id"] != "#changed" {
		t.Fatalf("reference was snapshotted: %v %v", value, err)
	}
	requireDocument(t, schema.Product().Identifier(schema.PropertyValue().Identifier("#1")),
		`{"@context":"https://schema.org","@type":"Product","identifier":{"@type":"PropertyValue","@id":"#1"}}`)
	requireDocument(t, schema.Thing().Referenced(), `{"@id":null}`)
	target := schema.Thing().Identifier(schema.PropertyValue()).SetProperty("@id", "#fallback")
	requireDocument(t, target.Referenced(), `{"@id":"#fallback"}`)
	got, err := target.Referenced().ToScript()
	want, wantErr := target.ToScript()
	if err != nil || wantErr != nil || got != want {
		t.Fatal("references must render the complete target as a script")
	}
}

func TestScriptSafetyAndEncodingErrors(t *testing.T) {
	entity := schema.Thing().Name(`</script><img src=x onerror="alert(1)"> & café`).SetNonce(`"><img onerror='x'>&`)
	graph := schema.NewGraph().Set(entity).SetNonce(`"><img onerror='x'>&`)
	multi := schema.NewMultiTypedEntity().Set(entity).SetNonce(`"><img onerror='x'>&`)
	for _, document := range []interface{ ToScript() (string, error) }{entity, graph, multi} {
		script, err := document.ToScript()
		if err != nil {
			t.Fatal(err)
		}
		if strings.Count(script, "<script") != 1 || strings.Count(script, "</script>") != 1 || strings.Contains(script, "<img") {
			t.Fatalf("unsafe script: %s", script)
		}
		if !strings.Contains(script, `nonce="&#34;&gt;&lt;img onerror=&#39;x&#39;&gt;&amp;"`) || !strings.Contains(script, `\u003c/script\u003e`) {
			t.Fatalf("missing escaping: %s", script)
		}
	}
	for _, value := range []any{func() {}, make(chan int), struct{ Name string }{"unsupported"}, math.NaN(), map[int]string{1: "x"}, json.RawMessage(`{} trailing`)} {
		entity := schema.Thing().SetProperty("bad", value)
		if script, err := entity.ToScript(); err == nil || script != "" {
			t.Fatalf("invalid property %T produced %q %v", value, script, err)
		}
	}
	cyclic := schema.Thing()
	cyclic.SetProperty("child", cyclic)
	if _, err := cyclic.ToArray(); !errors.Is(err, schema.ErrCycle) {
		t.Fatalf("cycle: %v", err)
	}
	values := map[string]any{}
	values["self"] = values
	if _, err := schema.Thing().SetProperty("map", values).ToArray(); !errors.Is(err, schema.ErrCycle) {
		t.Fatalf("map cycle: %v", err)
	}
	graph.Set(schema.Thing().SetProperty("graph", graph))
	if _, err := graph.ToJSON(); !errors.Is(err, schema.ErrCycle) {
		t.Fatalf("graph cycle: %v", err)
	}
	deep := schema.Thing().Identifier("#leaf").Referenced()
	for range 1001 {
		deep = schema.Thing().Identifier([]any{deep}).Referenced()
	}
	if _, err := deep.ToArray(); !errors.Is(err, schema.ErrCycle) {
		t.Fatalf("reference depth: %v", err)
	}
	target := schema.Thing()
	ref := target.Referenced()
	target.Identifier(map[string]any{"self": ref})
	if script, err := ref.ToScript(); !errors.Is(err, schema.ErrCycle) || script != "" {
		t.Fatalf("reference identifier cycle: %q %v", script, err)
	}
}

func TestGraphMembershipVisibilityAndOrdering(t *testing.T) {
	var graph schema.Graph
	graph.Person("a").Name("A")
	graph.Product().Name("Product").Brand(graph.Organization())
	graph.Person("b").Name("B")
	graph.Organization().Name("Later company")
	graph.HideAll("Organization").Hide("Person", "b")
	requireDocument(t, &graph, `{"@context":"https://schema.org","@graph":[
		{"@type":"Person","name":"A"},
		{"@type":"Product","name":"Product","brand":{"@type":"Organization","name":"Later company"}}
	]}`)
	if err := graph.Add(schema.Person(), "a"); !errors.Is(err, schema.ErrAlreadyExists) {
		t.Fatalf("duplicate: %v", err)
	}
	if _, err := graph.Get("Person", "missing"); !errors.Is(err, schema.ErrNotFound) {
		t.Fatalf("missing: %v", err)
	}
	if _, err := graph.GetOrCreate("NoSuchType"); !errors.Is(err, schema.ErrInvalidType) {
		t.Fatalf("invalid: %v", err)
	}
	node, err := graph.GetOrCreate("Person", "a")
	if err != nil || node.Builder() != graph.Person("a") {
		t.Fatal("lost node identity")
	}
	graph.HideAll("Person").Show("Person", "b")
	graph.Person("c").Name("C")
	graph.ShowAll("Organization").Hide("Organization").Show("Organization")
	graph.Set(schema.Person().Name("Replacement"), "b")
	if !graph.Has("Person", "a") || !graph.Remove("Person", "a") || graph.Remove("Person", "a") {
		t.Fatal("remove contract")
	}
	graph.HideAll("Product").HideAll("Organization")
	graph.SetContext([]any{schema.Context, map[string]any{"custom": "https://example.com/"}})
	requireDocument(t, &graph, `{"@context":["https://schema.org",{"custom":"https://example.com/"}],"@graph":[
		{"@type":"Person","name":"Replacement"},{"@type":"Person","name":"C"}]}`)
	nodes := graph.GetNodes()
	nodes[0].Node = schema.Thing()
	if graph.GetNodes()[0].Node.GetType() != "Product" {
		t.Fatal("GetNodes did not copy membership")
	}
	graph.When(true, func(g *schema.Graph) { g.ShowAll("Person") }).When(false, func(g *schema.Graph) { g.HideAll("Person") })
	var empty schema.Graph
	empty.HideAll("Person").Show("Person", "future")
	empty.Person("future").Name("Future")
	requireDocument(t, &empty, `{"@context":"https://schema.org","@graph":[{"@type":"Person","name":"Future"}]}`)
	requireDocument(t, schema.NewGraph(), `{"@context":"https://schema.org","@graph":[]}`)
}

type customBusiness struct{ *schema.Entity }

func (c *customBusiness) ToArray() (map[string]any, error) {
	value, err := c.Entity.ToArray()
	value["custom"] = true
	return value, err
}

func TestCustomTypesAcrossCollectionsAndNesting(t *testing.T) {
	custom := &customBusiness{schema.LocalBusiness().Name("Custom")}
	graph := schema.NewGraph().Set(custom)
	graph.LocalBusiness().Email("later@example.com")
	stored, err := graph.GetOrCreate("LocalBusiness")
	if err != nil || stored != custom {
		t.Fatal("custom implementation was replaced")
	}
	value := `{"@type":"LocalBusiness","name":"Custom","email":"later@example.com","custom":true}`
	requireDocument(t, graph, `{"@context":"https://schema.org","@graph":[`+value+`]}`)
	requireDocument(t, schema.Product().Brand(custom), `{"@context":"https://schema.org","@type":"Product","brand":`+value+`}`)
	multi := schema.NewMultiTypedEntity().Set(custom)
	multi.LocalBusiness().Name("Changed")
	requireDocument(t, multi, `{"@context":"https://schema.org","@type":["LocalBusiness"],"name":"Changed","email":"later@example.com","custom":true}`)
	graph.Set(schema.New("MyExtension").SetProperty("foo", "bar"))
	if !graph.Has("MyExtension") {
		t.Fatal("custom type was not inserted")
	}
}

func TestMultiTypedEntitiesAndWireNames(t *testing.T) {
	multi := schema.NewMultiTypedEntity()
	multi.HotelRoom().Name("Suite")
	multi.Product().Name("Later name").Offers(schema.Offer().Price(100000).PriceCurrency("USD"))
	multi.When(true, func(m *schema.MultiTypedEntity) {
		m.Product().AggregateRating(schema.AggregateRating().BestRating(5).WorstRating(4))
	})
	if err := multi.Add(schema.Product()); !errors.Is(err, schema.ErrAlreadyExists) {
		t.Fatalf("duplicate: %v", err)
	}
	if _, err := multi.Get("Missing"); !errors.Is(err, schema.ErrNotFound) {
		t.Fatalf("missing: %v", err)
	}
	if _, err := multi.GetOrCreate("Missing"); !errors.Is(err, schema.ErrInvalidType) {
		t.Fatalf("invalid: %v", err)
	}
	if !multi.Has("HotelRoom") || len(multi.GetNodes()) != 2 {
		t.Fatal("membership")
	}
	requireDocument(t, multi, `{"@context":"https://schema.org","@type":["HotelRoom","Product"],"name":"Later name",
		"offers":{"@type":"Offer","price":100000,"priceCurrency":"USD"},"aggregateRating":{"@type":"AggregateRating","bestRating":5,"worstRating":4}}`)
	requireDocument(t, schema.NewMultiTypedEntity(), `{"@context":"https://schema.org","@type":[]}`)
	model := schema.ThreeDimensionalModel().Name("Chair")
	requireDocument(t, model, `{"@context":"https://schema.org","@type":"3DModel","name":"Chair"}`)
	graph := schema.NewGraph()
	graph.ThreeDimensionalModel().Name("Chair")
	if _, err := graph.Get("3DModel"); err != nil {
		t.Fatal(err)
	}
	m := schema.NewMultiTypedEntity()
	m.ThreeDimensionalModel().Name("Chair")
	requireDocument(t, m, `{"@context":"https://schema.org","@type":["3DModel"],"name":"Chair"}`)
	book := schema.Book().BookFormat(schema.BookFormatTypeHardcover)
	if book.GetProperty("bookFormat") != "https://schema.org/Hardcover" {
		t.Fatal("enumeration URL")
	}
}

func ExampleLocalBusiness() {
	business := schema.LocalBusiness().Name("Spatie").Email("info@spatie.be").
		ContactPoint(schema.ContactPoint().AreaServed("Worldwide"))
	script, err := business.ToScript()
	if err != nil {
		panic(err)
	}
	fmt.Println(script)
	// Output: <script type="application/ld+json">{"@context":"https://schema.org","@type":"LocalBusiness","contactPoint":{"@type":"ContactPoint","areaServed":"Worldwide"},"email":"info@spatie.be","name":"Spatie"}</script>
}
