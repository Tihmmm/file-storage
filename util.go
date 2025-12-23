package main

func Contains(s []Permission, e Permission) bool {
	for _, a := range s {
		if a == e {
			return true
		}
	}
	return false
}

func Subslice(s1 []Permission, s2 []Permission) bool {
	if len(s1) > len(s2) {
		return false
	}
	for _, e := range s1 {
		if !Contains(s2, e) {
			return false
		}
	}
	return true
}
