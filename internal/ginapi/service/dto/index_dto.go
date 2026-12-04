package dto

type IndexDto struct{
	Name string
}

func NewIndexDto() IndexDto {
	return IndexDto{}
}

func (o *IndexDto) SetName(name string) {
	o.Name = name
}
