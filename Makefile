.PHONY: build clean

build:
	@make -C api build

clean:
	@make -C api clean

protogen:
	@make -C api protogen

setup:
	@brew install buf
	@make -C api protogen
