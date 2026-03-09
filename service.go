package main

type ForgeService struct {
	metals map[int]Metal
	nextID int
}

func NewForgeService() *ForgeService {
	return &ForgeService{metals: make(map[int]Metal), nextID: 1}
}

func (s *ForgeService) FindAll() []Metal {
	result := make([]Metal, 0, len(s.metals))
	for _, m := range s.metals {
		result = append(result, m)
	}
	return result
}
