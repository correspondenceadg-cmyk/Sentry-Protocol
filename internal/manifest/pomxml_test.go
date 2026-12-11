package manifest

import (
	"strings"
	"testing"
)

func TestParsePomXML(t *testing.T) {
	const doc = `<project>
  <groupId>com.example</groupId>
  <artifactId>app</artifactId>
  <dependencies>
    <dependency>
      <groupId>org.apache.commons</groupId>
      <artifactId>commons-lang3</artifactId>
      <version>3.12.0</version>
    </dependency>
    <dependency>
      <groupId>com.example</groupId>
      <artifactId>internal-lib</artifactId>
      <version>${internal.version}</version>
    </dependency>
  </dependencies>
  <dependencyManagement>
    <dependencies>
      <dependency>
        <groupId>junit</groupId>
        <artifactId>junit</artifactId>
        <version>4.13.2</version>
      </dependency>
    </dependencies>
  </dependencyManagement>
</project>`
	m, err := ParsePomXML(strings.NewReader(doc), "pom.xml")
	if err != nil {
		t.Fatalf("ParsePomXML: %v", err)
	}
	if m.Ecosystem != Maven {
		t.Fatalf("Ecosystem = %s, want maven", m.Ecosystem)
	}
	if len(m.Deps) != 2 {
		t.Fatalf("deps = %+v, want 2", m.Deps)
	}
	d, ok := m.Get("org.apache.commons:commons-lang3", KindPom)
	if !ok || !d.Resolvable {
		t.Fatalf("commons-lang3 = %+v", d)
	}
	d, ok = m.Get("com.example:internal-lib", KindPom)
	if !ok || d.Resolvable {
		t.Fatalf("internal-lib = %+v", d)
	}
	if _, ok := m.Get("junit:junit", KindPom); ok {
		t.Fatal("dependencyManagement leaked into deps")
	}
}
