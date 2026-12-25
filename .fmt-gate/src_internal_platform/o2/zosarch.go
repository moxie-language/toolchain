package platform

import "moxieout/moxierun"

func List() (list []OSArch) {
	return []OSArch{{moxierun.Lit("js"), moxierun.Lit("wasm")}, {moxierun.Lit("linux"), moxierun.Lit("amd64")}, {moxierun.Lit("linux"), moxierun.Lit("arm64")}}
}

func _distInfo() (info *moxierun.Map[OSArch, osArchInfo]) {
	return moxierun.MapLit[OSArch, osArchInfo](moxierun.Pair[OSArch, osArchInfo]{K: OSArch{moxierun.Lit("js"), moxierun.Lit("wasm")}, V: osArchInfo{}}, moxierun.Pair[OSArch, osArchInfo]{K: OSArch{moxierun.Lit("linux"), moxierun.Lit("amd64")}, V: osArchInfo{CgoSupported: true, FirstClass: true}}, moxierun.Pair[OSArch, osArchInfo]{K: OSArch{moxierun.Lit("linux"), moxierun.Lit("arm64")}, V: osArchInfo{CgoSupported: true, FirstClass: true}})
}
