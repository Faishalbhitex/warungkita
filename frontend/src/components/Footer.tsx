//@components:footer-begin
import { Link } from 'react-router-dom'
import { Facebook, Instagram, Twitter, Mail, Phone, MapPin } from 'lucide-react'

export default function Footer() {
  return (
    <footer className="bg-gray-900 text-gray-300">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-12">
        <div className="grid grid-cols-1 md:grid-cols-4 gap-8">
          {/* Brand */}
          <div>
            <h3 className="text-white text-xl font-bold mb-4">WarungKita</h3>
            <p className="text-sm mb-4">
              Platform e-commerce untuk UMKM Indonesia. Belanja mudah, cepat, dan terpercaya.
            </p>
            <div className="flex space-x-3">
              <a href="#" className="text-gray-400 hover:text-primary transition">
                <Facebook className="w-5 h-5" />
              </a>
              <a href="#" className="text-gray-400 hover:text-primary transition">
                <Instagram className="w-5 h-5" />
              </a>
              <a href="#" className="text-gray-400 hover:text-primary transition">
                <Twitter className="w-5 h-5" />
              </a>
            </div>
          </div>

          {/* Quick Links */}
          <div>
            <h4 className="text-white font-semibold mb-4">Link Cepat</h4>
            <ul className="space-y-2 text-sm">
              <li><Link to="/" className="hover:text-primary transition">Beranda</Link></li>
              <li><Link to="/products" className="hover:text-primary transition">Produk</Link></li>
              <li><Link to="/about" className="hover:text-primary transition">Tentang Kami</Link></li>
              <li><Link to="/contact" className="hover:text-primary transition">Kontak</Link></li>
            </ul>
          </div>

          {/* Categories */}
          <div>
            <h4 className="text-white font-semibold mb-4">Kategori</h4>
            <ul className="space-y-2 text-sm">
              <li><Link to="/products?category=elektronik" className="hover:text-primary transition">Elektronik</Link></li>
              <li><Link to="/products?category=fashion" className="hover:text-primary transition">Fashion</Link></li>
              <li><Link to="/products?category=makanan" className="hover:text-primary transition">Makanan</Link></li>
              <li><Link to="/products?category=kerajinan" className="hover:text-primary transition">Kerajinan</Link></li>
            </ul>
          </div>

          {/* Contact */}
          <div>
            <h4 className="text-white font-semibold mb-4">Kontak Kami</h4>
            <ul className="space-y-3 text-sm">
              <li className="flex items-start space-x-2">
                <MapPin className="w-4 h-4 mt-1 flex-shrink-0" />
                <span>Jl. Merdeka No. 123, Samarinda, Kalimantan Timur</span>
              </li>
              <li className="flex items-center space-x-2">
                <Phone className="w-4 h-4 flex-shrink-0" />
                <span>+62 812-3456-7890</span>
              </li>
              <li className="flex items-center space-x-2">
                <Mail className="w-4 h-4 flex-shrink-0" />
                <span>info@warungkita.com</span>
              </li>
            </ul>
          </div>
        </div>

        <div className="border-t border-gray-800 mt-8 pt-8 text-center text-sm">
          <p>&copy; {new Date().getFullYear()} WarungKita. All rights reserved.</p>
        </div>
      </div>
    </footer>
  )
}
//@components:footer-end
