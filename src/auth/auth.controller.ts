import { Body, Controller, Post } from '@nestjs/common';
import { AuthService } from './auth.service';
import { SignUpDTO } from './dto/sign-up.dto';
import { SignInDTO } from './dto/sign-in.dto';

@Controller('auth')
export class AuthController {
  constructor(private readonly auth: AuthService) {}

  @Post('/signup')
  async signUp(@Body() dto: SignUpDTO) {
    return this.auth.signUp(dto);
  }

  @Post('/signin')
  async signIn(@Body() dto: SignInDTO) {
    return this.auth.signIn(dto);
  }
}
