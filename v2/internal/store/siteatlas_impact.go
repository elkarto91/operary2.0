package store

import (
 "context"

 "github.com/elkarto91/operary2.0/v2/internal/identity"
)

type ImpactFinding struct{NodeID string `json:"node_id"`;Label string `json:"label"`;Depth int `json:"depth"`;Evidence string `json:"evidence"`;Confidence string `json:"confidence"` }
type ImpactPreview struct{
 RootID string `json:"root_id"`
 Direction string `json:"direction"`
 MaxDepth int `json:"max_depth"`
 Affected []ImpactFinding `json:"affected"`
 UnverifiedEdges int `json:"unverified_edges"`
 Incomplete bool `json:"incomplete"`
}
func(s *Store)ImpactPreview(ctx context.Context,p identity.Principal,tenant,site,root,direction string,depth int)(ImpactPreview,error){
 if !recordID.MatchString(root)||depth<1||depth>4||(direction!="downstream"&&direction!="upstream"){return ImpactPreview{},ErrBadInput}
 graph,err:=s.Graph(ctx,p,tenant,site);if err!=nil{return ImpactPreview{},err}
 nodes:=map[string]GraphNode{}
 for _,node:=range graph.Nodes{nodes[node.ID]=node}
 if _,ok:=nodes[root];!ok{return ImpactPreview{},ErrNotFound}
 out:=ImpactPreview{RootID:root,Direction:direction,MaxDepth:depth,Affected:[]ImpactFinding{}}
 type item struct{id string;level int}
 queue:=[]item{{root,0}}
 visited:=map[string]bool{root:true}
 for len(queue)>0{
  current:=queue[0];queue=queue[1:]
  if current.level>=depth{continue}
  for _,edge:=range graph.Edges{
   // Treat only directed dependency semantics as impact propagation.
   // CONNECTS_TO is connectivity, not automatically business critical.
   if edge.Relation!="DEPENDS_ON"&&edge.Relation!="SUPPORTS_OPERATION"&&edge.Relation!="HOSTS"{continue}
   next:=""
   if direction=="downstream" && edge.To==current.id{next=edge.From}
   if direction=="upstream" && edge.From==current.id{next=edge.To}
   if next==""||visited[next]{continue}
   node,ok:=nodes[next];if !ok{out.Incomplete=true;continue}
   visited[next]=true
   confidence:=edge.Confidence
   if edge.Verification!="verified"{confidence="unknown";out.UnverifiedEdges++}
   out.Affected=append(out.Affected,ImpactFinding{NodeID:next,Label:node.Label,Depth:current.level+1,Evidence:edge.EvidenceRef,Confidence:confidence})
   queue=append(queue,item{next,current.level+1})
  }
 }
 // List views have caps (500 nodes, 1000 edges). Never declare a complete
 // assessment if a cap may have truncated the graph or evidence is unverified.
 if len(graph.Nodes)>=500||len(graph.Edges)>=1000||out.UnverifiedEdges>0{out.Incomplete=true}
 return out,nil
}