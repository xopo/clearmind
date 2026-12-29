class Clearmind < Formula
  desc "TUI flashcard app for investigation"
  homepage "https://github.com/xopo/clearmind"
  version "1.0.3"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/xopo/clearmind/releases/download/v1.0.3/clearmind-darwin-arm64"
      sha256 "e8ea96192594f0fe2bd486857cf507f144afe8966b6fac8f5de94ccab18b21a8"
    end
  end

  on_linux do
    on_intel do
      url "https://github.com/xopo/clearmind/releases/download/v1.0.3/clearmind-linux-amd64"
      sha256 "c886097ce5e0e6676c7e2c5a8e83e09f7671824e8105759304d3ac97f3e21ce2"
    end
  end

  def install
    if OS.mac?
      bin.install "clearmind-darwin-arm64" => "clearmind"
    else
      bin.install "clearmind-linux-amd64" => "clearmind"
    end
  end

  test do
    assert_predicate bin/"clearmind", :exist?
  end
end
