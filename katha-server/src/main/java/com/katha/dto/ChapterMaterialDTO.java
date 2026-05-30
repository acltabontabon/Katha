package com.katha.dto;

import java.util.List;

public record ChapterMaterialDTO(List<MaterialFragmentDTO> fragments, MaterialThreadDTO thread) {
}
