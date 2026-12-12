package main
import("encoding/json";"net/http";"net/http/httptest";"os";"path/filepath";"testing")
func TestMaterialDetails(t *testing.T){
 uid:="123e4567-e89b-42d3-a456-426614174000"
 idx:=detailIndex{Format:"meltstock-material-details-v1",Count:1,Records:map[string]detailRecord{uid:{Source:"materials/example.yaml",Material:json.RawMessage(`{"uuid":"123e4567-e89b-42d3-a456-426614174000","name":"Test"}`)}}}
 b,_:=json.Marshal(idx);p:=filepath.Join(t.TempDir(),"details.json");if err:=os.WriteFile(p,b,0600);err!=nil{t.Fatal(err)}
 mux:=http.NewServeMux();addMaterialDetails(mux,p)
 w:=httptest.NewRecorder();mux.ServeHTTP(w,httptest.NewRequest("GET","/api/v1/materials/details/"+uid,nil))
 if w.Code!=200{t.Fatalf("status %d: %s",w.Code,w.Body.String())}
 var result detailRecord;if err:=json.Unmarshal(w.Body.Bytes(),&result);err!=nil||result.Source!="materials/example.yaml"{t.Fatalf("invalid result %+v %v",result,err)}
}
