class Clearmind < Formula
  desc "TUI flashcard app for investigation"
  homepage "https://github.com/xopo/clearmind"
  version "1.0.1"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/xopo/clearmind/releases/download/v1.0.2/clearmind-darwin-arm64"
      sha256 "39610ad34880c0bc942edace69fefbd83163e6a8047a7ab727ffbe84db1f5579"
    end
  end

  on_linux do
    on_intel do
      url "https://github.com/xopo/clearmind/releases/download/v1.0.2/clearmind-linux-amd64"
      sha256 "af0781037371cd2235c3af30c3723c4be9835a6a0f38ce17ea2c9ce39b702fce"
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
